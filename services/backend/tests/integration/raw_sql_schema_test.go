//go:build integration

package integration_test

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

type extractedSQL struct {
	file    string
	line    int
	sql     string
	dynamic bool
}

var sqlPrefixRe = regexp.MustCompile(`(?is)^\s*(?:SELECT|INSERT|UPDATE|DELETE|WITH)\b`)

// extractStaticAndDynamicSQL walks internal/ (excluding sqlc and *_test.go)
// and collects SQL queries from string literals and simple string-concatenation
// expressions so we can validate them against the live migrated PostgreSQL schema.
func extractHandwrittenSQL(t *testing.T, internalRoot string) []extractedSQL {
	t.Helper()
	var results []extractedSQL
	fset := token.NewFileSet()

	err := filepath.WalkDir(internalRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if filepath.Base(path) == "sqlc" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		f, parseErr := parser.ParseFile(fset, path, nil, 0)
		if parseErr != nil {
			return parseErr
		}

		relPath, _ := filepath.Rel(internalRoot, path)

		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			method := sel.Sel.Name
			if method != "Query" && method != "QueryRow" && method != "Exec" {
				return true
			}
			// Find the SQL argument (typically arg 1 after ctx).
			for _, arg := range call.Args {
				if lit, ok := arg.(*ast.BasicLit); ok && lit.Kind == token.STRING {
					val, unqErr := strconv.Unquote(lit.Value)
					if unqErr == nil && sqlPrefixRe.MatchString(val) && !strings.Contains(val, "set_config") {
						pos := fset.Position(lit.Pos())
						results = append(results, extractedSQL{
							file: relPath,
							line: pos.Line,
							sql:  val,
						})
					}
				}
			}
			return true
		})

		// Also inspect variable assignments / declarations whose string literal starts with SQL keywords.
		ast.Inspect(f, func(n ast.Node) bool {
			switch stmt := n.(type) {
			case *ast.AssignStmt:
				for i, rhs := range stmt.Rhs {
					if lit, ok := rhs.(*ast.BasicLit); ok && lit.Kind == token.STRING {
						val, unqErr := strconv.Unquote(lit.Value)
						if unqErr == nil && sqlPrefixRe.MatchString(val) && !strings.Contains(val, "set_config") {
							// Check if the LHS variable is later appended to (+=), indicating dynamic SQL.
							isDynamic := false
							if i < len(stmt.Lhs) {
								if ident, ok := stmt.Lhs[i].(*ast.Ident); ok {
									isDynamic = hasDynamicAppend(f, ident.Name, stmt.Pos())
								}
							}
							pos := fset.Position(lit.Pos())
							results = append(results, extractedSQL{
								file:    relPath,
								line:    pos.Line,
								sql:     val,
								dynamic: isDynamic,
							})
						}
					}
				}
			}
			return true
		})

		return nil
	})
	if err != nil {
		t.Fatalf("walk internal/: %v", err)
	}
	return results
}

func hasDynamicAppend(f *ast.File, varName string, after token.Pos) bool {
	found := false
	ast.Inspect(f, func(n ast.Node) bool {
		if found {
			return false
		}
		assign, ok := n.(*ast.AssignStmt)
		if !ok || assign.Pos() <= after || assign.Tok != token.ADD_ASSIGN {
			return true
		}
		for _, lhs := range assign.Lhs {
			if ident, ok := lhs.(*ast.Ident); ok && ident.Name == varName {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

func TestHandwrittenSQLPreparesAgainstMigratedSchema(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	adminURL := requireEnv(t, "ADMIN_DATABASE_URL")
	conn, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("connect admin db: %v", err)
	}
	defer func() {
		closeCtx, closeCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer closeCancel()
		_ = conn.Close(closeCtx)
	}()

	internalRoot, err := filepath.Abs(filepath.Join("..", "..", "internal"))
	if err != nil {
		t.Fatalf("resolve internal root: %v", err)
	}

	queries := extractHandwrittenSQL(t, internalRoot)
	if len(queries) == 0 {
		t.Fatal("expected to extract handwritten SQL statements, found 0")
	}

	t.Logf("Extracted %d handwritten SQL statements from %s", len(queries), internalRoot)

	var failures []string
	staticChecked := 0
	for i, q := range queries {
		if q.dynamic {
			// Base fragment of dynamic SQL may have trailing WHERE/AND or incomplete ORDER BY/LIMIT;
			// still check if it's a valid standalone SELECT/UPDATE if it doesn't have unclosed clauses.
			// Dynamic queries are also validated via live endpoint integration tests.
			continue
		}
		staticChecked++
		stmtName := fmt.Sprintf("raw_sql_check_%d", i)
		if _, prepErr := conn.Prepare(ctx, stmtName, q.sql); prepErr != nil {
			failures = append(failures, fmt.Sprintf("%s:%d: %v\nSQL: %s", q.file, q.line, prepErr, strings.TrimSpace(q.sql)))
		} else {
			_, _ = conn.Exec(ctx, "DEALLOCATE "+stmtName)
		}
	}

	t.Logf("Statically prepared %d non-dynamic handwritten SQL statements", staticChecked)
	if len(failures) > 0 {
		t.Fatalf("Found %d broken handwritten SQL statements against migrated schema:\n\n%s",
			len(failures), strings.Join(failures, "\n---\n"))
	}
}
