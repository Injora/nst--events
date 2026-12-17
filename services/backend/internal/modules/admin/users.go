package admin

import (
	"encoding/csv"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/httputil"
)

func (h *Handler) listUsers(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	limit := httputil.ParseLimit(r, 50, 200)
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	roleFilter := strings.TrimSpace(r.URL.Query().Get("role"))
	ctx := r.Context()
	var items []map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		q := `SELECT id, email, full_name, global_role::text, security_version, created_at, deleted_at FROM users WHERE deleted_at IS NULL`
		args := []any{}
		idx := 1
		if search != "" {
			q += ` AND (email ILIKE $` + strconv.Itoa(idx) + ` OR full_name ILIKE $` + strconv.Itoa(idx) + `)`
			args = append(args, "%"+search+"%")
			idx++
		}
		if roleFilter != "" {
			q += ` AND global_role::text = $` + strconv.Itoa(idx)
			args = append(args, roleFilter)
			idx++
		}
		q += ` ORDER BY created_at DESC LIMIT $` + strconv.Itoa(idx)
		args = append(args, limit)
		rows, qErr := tx.Query(ctx, q, args...)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id uuid.UUID
			var email, fullName, role string
			var secVer int32
			var createdAt time.Time
			var deletedAt pgtype.Timestamptz
			if sErr := rows.Scan(&id, &email, &fullName, &role, &secVer, &createdAt, &deletedAt); sErr != nil {
				return sErr
			}
			items = append(items, map[string]any{
				"id": id.String(), "email": email, "full_name": fullName, "global_role": role,
				"security_version": secVer, "created_at": createdAt.UTC().Format(time.RFC3339Nano),
			})
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) getUser(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	targetID, err := httputil.ParseUUIDParam(r, "userId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var resp map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var email, fullName, role string
		var secVer int32
		var createdAt time.Time
		if qErr := tx.QueryRow(ctx, `SELECT email, full_name, global_role::text, security_version, created_at FROM users WHERE id = $1`, targetID).
			Scan(&email, &fullName, &role, &secVer, &createdAt); qErr != nil {
			if errors.Is(qErr, pgx.ErrNoRows) {
				return httputil.NotFound("User not found")
			}
			return qErr
		}
		resp = map[string]any{
			"id": targetID.String(), "email": email, "full_name": fullName,
			"global_role": role, "security_version": secVer, "created_at": createdAt.UTC().Format(time.RFC3339Nano),
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) updateUserRole(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	targetID, err := httputil.ParseUUIDParam(r, "userId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Role string `json:"role"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	if !isValidGlobalRole(body.Role) {
		httputil.HandleError(w, httputil.BadRequest("Invalid global role"))
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		tag, uErr := tx.Exec(ctx, `UPDATE users SET global_role = $2::"GlobalRole", updated_at = now() WHERE id = $1`, targetID, body.Role)
		if uErr != nil {
			return uErr
		}
		if tag.RowsAffected() == 0 {
			return httputil.NotFound("User not found")
		}
		if _, sErr := tx.Exec(ctx, `SELECT increment_user_security_version($1::uuid)`, targetID); sErr != nil {
			return sErr
		}
		_, rErr := tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`, targetID)
		return rErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"id": targetID.String(), "global_role": body.Role})
}

func (h *Handler) provisionUser(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Email      string `json:"email"`
		FullName   string `json:"full_name"`
		GlobalRole string `json:"global_role"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	body.Email = strings.TrimSpace(strings.ToLower(body.Email))
	if body.GlobalRole == "" {
		body.GlobalRole = "FACULTY_MENTOR"
	}
	if !strings.Contains(body.Email, "@") || !isValidGlobalRole(body.GlobalRole) {
		httputil.HandleError(w, httputil.BadRequest("valid email and global_role are required"))
		return
	}
	ctx := r.Context()
	var id uuid.UUID
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		return tx.QueryRow(ctx, `
			INSERT INTO users (id, google_sub, email, full_name, global_role, updated_at)
			VALUES (gen_random_uuid(), $1, $2, $3, $4::"GlobalRole", now())
			RETURNING id
		`, "provisioned:"+uuid.New().String(), body.Email, strings.TrimSpace(body.FullName), body.GlobalRole).Scan(&id)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"id": id.String(), "email": body.Email, "global_role": body.GlobalRole})
}

func (h *Handler) getUserSessions(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	targetID, err := httputil.ParseUUIDParam(r, "userId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var items []map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		rows, qErr := tx.Query(ctx, `SELECT id, family_id, user_agent, ip_address, expires_at, revoked_at, created_at FROM refresh_tokens WHERE user_id = $1 ORDER BY created_at DESC LIMIT 50`, targetID)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id, famID uuid.UUID
			var ua, ip pgtype.Text
			var exp, created time.Time
			var rev pgtype.Timestamptz
			if sErr := rows.Scan(&id, &famID, &ua, &ip, &exp, &rev, &created); sErr != nil {
				return sErr
			}
			var revAt any
			if rev.Valid {
				revAt = rev.Time.UTC().Format(time.RFC3339Nano)
			}
			items = append(items, map[string]any{
				"id": id.String(), "family_id": famID.String(), "user_agent": nullableText(ua), "ip_address": nullableText(ip),
				"expires_at": exp.UTC().Format(time.RFC3339Nano), "revoked_at": revAt, "created_at": created.UTC().Format(time.RFC3339Nano),
			})
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) revokeUserSessions(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	targetID, err := httputil.ParseUUIDParam(r, "userId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		if _, sErr := tx.Exec(ctx, `SELECT increment_user_security_version($1::uuid)`, targetID); sErr != nil {
			return sErr
		}
		_, rErr := tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`, targetID)
		return rErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"status": "revoked"})
}

func (h *Handler) updateUserBatch(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	targetID, err := httputil.ParseUUIDParam(r, "userId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		BatchID string `json:"batch_id"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	bid, pErr := uuid.Parse(strings.TrimSpace(body.BatchID))
	if pErr != nil || bid == uuid.Nil {
		httputil.HandleError(w, httputil.BadRequest("valid batch_id is required"))
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		_, uErr := tx.Exec(ctx, `
			INSERT INTO user_academic_profiles (id, user_id, batch_id, assignment_source, assigned_by, updated_at)
			VALUES (gen_random_uuid(), $1, $2, 'ADMIN_OVERRIDE', $3, now())
			ON CONFLICT (user_id) DO UPDATE SET batch_id = EXCLUDED.batch_id, assignment_source = 'ADMIN_OVERRIDE', assigned_by = EXCLUDED.assigned_by, updated_at = now()
		`, targetID, bid, uid)
		return uErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"user_id": targetID.String(), "batch_id": bid.String()})
}

func (h *Handler) listStudents(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	limit := httputil.ParseLimit(r, 50, 200)
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	ctx := r.Context()
	var items []map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		q := `SELECT id, normalized_email, status::text, created_at FROM authorized_students`
		args := []any{limit}
		if search != "" {
			q += ` WHERE normalized_email ILIKE $2`
			args = append(args, "%"+search+"%")
		}
		q += ` ORDER BY created_at DESC LIMIT $1`
		rows, qErr := tx.Query(ctx, q, args...)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id uuid.UUID
			var email, status string
			var createdAt time.Time
			if sErr := rows.Scan(&id, &email, &status, &createdAt); sErr != nil {
				return sErr
			}
			items = append(items, map[string]any{"id": id.String(), "normalized_email": email, "status": status, "created_at": createdAt.UTC().Format(time.RFC3339Nano)})
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) addStudent(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Email string `json:"email"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	email := strings.TrimSpace(strings.ToLower(body.Email))
	if !strings.Contains(email, "@") {
		httputil.HandleError(w, httputil.BadRequest("valid email is required"))
		return
	}
	ctx := r.Context()
	var id uuid.UUID
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		return tx.QueryRow(ctx, `
			INSERT INTO authorized_students (id, normalized_email, status, created_by, updated_by, updated_at)
			VALUES (gen_random_uuid(), $1, 'ACTIVE', $2, $2, now())
			RETURNING id
		`, email, uid).Scan(&id)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"id": id.String(), "normalized_email": email, "status": "ACTIVE"})
}

func (h *Handler) importStudentsCSV(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 2*1024*1024)
	if err := r.ParseMultipartForm(2 * 1024 * 1024); err != nil {
		httputil.HandleError(w, httputil.BadRequest("invalid multipart upload (max 2MB)"))
		return
	}
	f, _, err := r.FormFile("file")
	if err != nil {
		httputil.HandleError(w, httputil.BadRequest("file field is required"))
		return
	}
	defer func() { _ = f.Close() }()

	cr := csv.NewReader(f)
	header, err := cr.Read()
	if err != nil {
		httputil.HandleError(w, httputil.BadRequest("invalid CSV header"))
		return
	}
	emailCol := -1
	for i, col := range header {
		c := strings.TrimPrefix(strings.TrimSpace(strings.ToLower(col)), "\ufeff")
		if c == "email" {
			emailCol = i
			break
		}
	}
	if emailCol < 0 {
		httputil.HandleError(w, httputil.BadRequest("CSV must contain an email column"))
		return
	}

	var emails []string
	for {
		rec, rErr := cr.Read()
		if errors.Is(rErr, io.EOF) {
			break
		}
		if rErr != nil {
			httputil.HandleError(w, httputil.BadRequest("malformed CSV row"))
			return
		}
		if len(emails) >= 5000 {
			httputil.HandleError(w, httputil.BadRequest("Maximum row limit of 5000 exceeded"))
			return
		}
		if emailCol < len(rec) {
			e := strings.TrimSpace(strings.ToLower(rec[emailCol]))
			if strings.Contains(e, "@") {
				emails = append(emails, e)
			}
		}
	}

	ctx := r.Context()
	var imported int64
	if len(emails) > 0 {
		err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
			if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
				return sErr
			}
			tag, iErr := tx.Exec(ctx, `
				INSERT INTO authorized_students (id, normalized_email, status, created_by, updated_by, updated_at)
				SELECT gen_random_uuid(), e, 'ACTIVE', $2, $2, now()
				FROM unnest($1::text[]) AS e
				ON CONFLICT (normalized_email) DO NOTHING
			`, emails, uid)
			if iErr != nil {
				return iErr
			}
			imported = tag.RowsAffected()
			return nil
		})
		if err != nil {
			httputil.HandleError(w, err)
			return
		}
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"imported": imported, "total_rows": len(emails)})
}

func (h *Handler) deleteStudent(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	sid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var deletedEmail string
		dErr := tx.QueryRow(ctx, `DELETE FROM authorized_students WHERE id = $1 RETURNING normalized_email`, sid).Scan(&deletedEmail)
		if errors.Is(dErr, pgx.ErrNoRows) {
			return httputil.NotFound("Authorized student not found")
		}
		if dErr != nil {
			return dErr
		}
		// L3: Invalidate active sessions and increment security_version for the removed student.
		var removedUID uuid.UUID
		if uErr := tx.QueryRow(ctx, `
			UPDATE users
			SET security_version = security_version + 1, updated_at = now()
			WHERE LOWER(email) = $1 AND deleted_at IS NULL
			RETURNING id
		`, strings.ToLower(strings.TrimSpace(deletedEmail))).Scan(&removedUID); uErr == nil {
			if _, rErr := tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`, removedUID); rErr != nil {
				return rErr
			}
		} else if !errors.Is(uErr, pgx.ErrNoRows) {
			return uErr
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func isValidGlobalRole(role string) bool {
	return role == "STUDENT" || role == "FACULTY_MENTOR" || role == "FACULTY_ADMIN" || role == "PLATFORM_ADMIN"
}
