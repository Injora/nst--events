package server

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/nst-sdc/nst--events/services/backend/internal/auth"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/openapi"
	"github.com/nst-sdc/nst--events/services/backend/internal/observability"
	"github.com/nst-sdc/nst--events/services/backend/internal/realtime"
)

func TestOpenAPIRouteParity(t *testing.T) {
	t.Parallel()

	logger := observability.NewLogger(io.Discard, slog.LevelError)
	metrics := observability.NewMetrics()
	cfg := testConfig("test", "metrics-secret-token")
	cfg.JWTSecret = "0123456789abcdef0123456789abcdef"
	r := NewRouter(RouterDeps{
		Config:      cfg,
		Logger:      logger,
		Metrics:     metrics,
		Health:      stubHealth{},
		AuthService: &auth.Service{},
		Pool:        &database.AppPool{},
		SSEHub:      &realtime.Hub{},
	})

	routes, ok := r.(chi.Routes)
	if !ok {
		t.Fatal("expected NewRouter to return chi.Routes")
	}

	swagger, err := openapi.GetSpec()
	if err != nil {
		t.Fatalf("GetSwagger: %v", err)
	}

	// Internal operational/documentation paths intentionally excluded from the public API contract.
	excluded := map[string]bool{
		"/metrics": true,
	}

	var missing []string
	err = chi.Walk(routes, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if method == http.MethodHead || method == http.MethodOptions {
			return nil
		}
		if excluded[route] {
			return nil
		}
		// Chi emits "/*/" when a sub-router is mounted at "/" inside r.Route("/prefix", ...).
		route = strings.ReplaceAll(route, "/*/", "/")
		// Normalize trailing slash if any (except root "/").
		if len(route) > 1 {
			route = strings.TrimSuffix(route, "/")
		}
		// OpenAPI forbids two paths differing only by parameter name (/v1/projects/{id} vs /v1/projects/{slug}).
		if route == "/v1/projects/{slug}" {
			route = "/v1/projects/{id}"
		}
		pathItem := swagger.Paths.Find(route)
		if pathItem == nil {
			missing = append(missing, fmt.Sprintf("%s %s (missing path)", method, route))
			return nil
		}
		if pathItem.GetOperation(method) == nil {
			missing = append(missing, fmt.Sprintf("%s %s (missing operation)", method, route))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("chi.Walk: %v", err)
	}

	sort.Strings(missing)
	if len(missing) > 0 {
		t.Fatalf("OpenAPI route parity check failed (%d missing route operations):\n%s", len(missing), strings.Join(missing, "\n"))
	}
}
