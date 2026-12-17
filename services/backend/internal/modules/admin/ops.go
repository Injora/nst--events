package admin

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/httputil"
)

func (h *Handler) listAuditLogs(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	limit := httputil.ParseLimit(r, 50, 200)
	ctx := r.Context()
	var items []map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		rows, qErr := tx.Query(ctx, `
			SELECT al.id, al.actor_id, al.action, al.entity_type, al.entity_id,
				al.previous_state::text, al.new_state::text, al.ip_address, al.created_at,
				u.email, u.full_name
			FROM audit_logs al
			LEFT JOIN users u ON u.id = al.actor_id
			ORDER BY al.id DESC
			LIMIT $1
		`, limit)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0, limit)
		for rows.Next() {
			var id int64
			var actorID, entityID pgtype.UUID
			var action, entityType string
			var prevRaw, newRaw, ipAddr, actorEmail, actorName pgtype.Text
			var createdAt time.Time
			if sErr := rows.Scan(&id, &actorID, &action, &entityType, &entityID, &prevRaw, &newRaw, &ipAddr, &createdAt, &actorEmail, &actorName); sErr != nil {
				return sErr
			}
			var prevState, newState any
			if prevRaw.Valid && prevRaw.String != "" {
				_ = json.Unmarshal([]byte(prevRaw.String), &prevState)
			}
			if newRaw.Valid && newRaw.String != "" {
				_ = json.Unmarshal([]byte(newRaw.String), &newState)
			}
			items = append(items, map[string]any{
				"id":             id,
				"actor_id":       nullableUUID(actorID),
				"action":         action,
				"entity_type":    entityType,
				"entity_id":      nullableUUID(entityID),
				"previous_state": prevState,
				"new_state":      newState,
				"ip_address":     nullableText(ipAddr),
				"created_at":     createdAt.UTC().Format(time.RFC3339Nano),
				"actor": map[string]any{
					"email":     nullableText(actorEmail),
					"full_name": nullableText(actorName),
				},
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

func (h *Handler) createProgram(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Name string `json:"name"`
		Code string `json:"code"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	body.Code = strings.TrimSpace(strings.ToUpper(body.Code))
	if body.Name == "" || body.Code == "" {
		httputil.HandleError(w, httputil.BadRequest("name and code are required"))
		return
	}
	ctx := r.Context()
	var resp map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var id uuid.UUID
		var createdAt time.Time
		if qErr := tx.QueryRow(ctx,
			`INSERT INTO academic_programs (id, name, code, updated_at) VALUES (gen_random_uuid(), $1, $2, now()) RETURNING id, created_at`,
			body.Name, body.Code,
		).Scan(&id, &createdAt); qErr != nil {
			return qErr
		}
		resp = map[string]any{"id": id.String(), "name": body.Name, "code": body.Code, "created_at": createdAt.UTC().Format(time.RFC3339Nano)}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"data": resp})
}

func (h *Handler) updateProgram(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	pid, err := httputil.ParseUUIDParam(r, "programId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Name *string `json:"name"`
		Code *string `json:"code"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var resp map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var name, code string
		if qErr := tx.QueryRow(ctx,
			`UPDATE academic_programs SET name = COALESCE($2, name), code = COALESCE($3, code), updated_at = now() WHERE id = $1 RETURNING name, code`,
			pid, optTrimmed(body.Name), optUpperTrimmed(body.Code),
		).Scan(&name, &code); qErr != nil {
			return qErr
		}
		resp = map[string]any{"id": pid.String(), "name": name, "code": code}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": resp})
}

func (h *Handler) createBatch(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		ProgramID      string `json:"program_id"`
		AdmissionYear  int32  `json:"admission_year"`
		GraduationYear int32  `json:"graduation_year"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	pid, pErr := uuid.Parse(strings.TrimSpace(body.ProgramID))
	if pErr != nil || pid == uuid.Nil || body.AdmissionYear < 2000 || body.GraduationYear <= body.AdmissionYear {
		httputil.HandleError(w, httputil.BadRequest("valid program_id, admission_year, and graduation_year > admission_year are required"))
		return
	}
	ctx := r.Context()
	var resp map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var id uuid.UUID
		if qErr := tx.QueryRow(ctx,
			`INSERT INTO academic_batches (id, program_id, admission_year, graduation_year, updated_at) VALUES (gen_random_uuid(), $1, $2, $3, now()) RETURNING id`,
			pid, body.AdmissionYear, body.GraduationYear,
		).Scan(&id); qErr != nil {
			return qErr
		}
		resp = map[string]any{"id": id.String(), "program_id": pid.String(), "admission_year": body.AdmissionYear, "graduation_year": body.GraduationYear}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"data": resp})
}

func (h *Handler) updateBatch(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	bid, err := httputil.ParseUUIDParam(r, "batchId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		AdmissionYear  *int32 `json:"admission_year"`
		GraduationYear *int32 `json:"graduation_year"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var resp map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var adm, grad int32
		if qErr := tx.QueryRow(ctx,
			`UPDATE academic_batches SET admission_year = COALESCE($2, admission_year), graduation_year = COALESCE($3, graduation_year), updated_at = now() WHERE id = $1 RETURNING admission_year, graduation_year`,
			bid, optInt4(body.AdmissionYear), optInt4(body.GraduationYear),
		).Scan(&adm, &grad); qErr != nil {
			return qErr
		}
		resp = map[string]any{"id": bid.String(), "admission_year": adm, "graduation_year": grad}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": resp})
}

func (h *Handler) listRateLimits(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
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
		rows, qErr := tx.Query(ctx, `SELECT bucket, max_total, enabled, updated_at FROM rate_limit_settings ORDER BY bucket ASC`)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var bucket string
			var maxTotal int32
			var enabled bool
			var updatedAt time.Time
			if sErr := rows.Scan(&bucket, &maxTotal, &enabled, &updatedAt); sErr != nil {
				return sErr
			}
			items = append(items, map[string]any{"bucket": bucket, "max_total": maxTotal, "enabled": enabled, "updated_at": updatedAt.UTC().Format(time.RFC3339Nano)})
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) updateRateLimitBucket(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	bucket := strings.TrimSpace(chi.URLParam(r, "bucket"))
	var body struct {
		MaxTotal int32 `json:"max_total"`
		Enabled  *bool `json:"enabled"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	if bucket == "" || body.MaxTotal <= 0 || body.Enabled == nil {
		httputil.HandleError(w, httputil.BadRequest("bucket, positive max_total, and enabled are required"))
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		if _, qErr := tx.Exec(ctx, `
			INSERT INTO rate_limit_settings (bucket, max_total, enabled, updated_by, updated_at)
			VALUES ($1, $2, $3, $4, now())
			ON CONFLICT (bucket) DO UPDATE SET max_total = EXCLUDED.max_total, enabled = EXCLUDED.enabled, updated_by = EXCLUDED.updated_by, updated_at = now()
		`, bucket, body.MaxTotal, *body.Enabled, uid); qErr != nil {
			return qErr
		}
		_, nErr := tx.Exec(ctx, `SELECT pg_notify('rate_limit_settings_changed', $1)`, bucket)
		return nErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"bucket": bucket, "max_total": body.MaxTotal, "enabled": *body.Enabled})
}

func (h *Handler) resetRateLimits(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		if _, dErr := tx.Exec(ctx, `DELETE FROM rate_limit_settings`); dErr != nil {
			return dErr
		}
		_, nErr := tx.Exec(ctx, `SELECT pg_notify('rate_limit_settings_changed', 'reset')`)
		return nErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"status": "reset"})
}

func (h *Handler) listRateLimitOverrides(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	limit := httputil.ParseLimit(r, 50, 200)
	ctx := r.Context()
	var items []map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		rows, qErr := tx.Query(ctx, `SELECT id, subject_type, subject, mode, custom_max, expires_at, reason, created_at FROM rate_limit_overrides ORDER BY created_at DESC LIMIT $1`, limit)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id uuid.UUID
			var stype, subj, mode string
			var customMax pgtype.Int4
			var expiresAt pgtype.Timestamptz
			var reason pgtype.Text
			var createdAt time.Time
			if sErr := rows.Scan(&id, &stype, &subj, &mode, &customMax, &expiresAt, &reason, &createdAt); sErr != nil {
				return sErr
			}
			var cm any
			if customMax.Valid {
				cm = customMax.Int32
			}
			var ea any
			if expiresAt.Valid {
				ea = expiresAt.Time.UTC().Format(time.RFC3339Nano)
			}
			items = append(items, map[string]any{
				"id": id.String(), "subject_type": stype, "subject": subj, "mode": mode,
				"custom_max": cm, "expires_at": ea, "reason": nullableText(reason), "created_at": createdAt.UTC().Format(time.RFC3339Nano),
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

func (h *Handler) createRateLimitOverride(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		SubjectType string  `json:"subject_type"`
		Subject     string  `json:"subject"`
		Mode        string  `json:"mode"`
		CustomMax   *int32  `json:"custom_max"`
		ExpiresAt   *string `json:"expires_at"`
		Reason      *string `json:"reason"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	if (body.SubjectType != "IP" && body.SubjectType != "USER") || strings.TrimSpace(body.Subject) == "" {
		httputil.HandleError(w, httputil.BadRequest("valid subject_type and subject are required"))
		return
	}
	var exp pgtype.Timestamptz
	if body.ExpiresAt != nil && *body.ExpiresAt != "" {
		t, pErr := time.Parse(time.RFC3339, *body.ExpiresAt)
		if pErr != nil {
			httputil.HandleError(w, httputil.BadRequest("invalid expires_at RFC3339 timestamp"))
			return
		}
		exp = pgtype.Timestamptz{Time: t, Valid: true}
	}
	ctx := r.Context()
	var id uuid.UUID
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		if qErr := tx.QueryRow(ctx, `
			INSERT INTO rate_limit_overrides (id, subject_type, subject, mode, custom_max, expires_at, reason, created_by)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7)
			RETURNING id
		`, body.SubjectType, strings.TrimSpace(body.Subject), body.Mode, optInt4(body.CustomMax), exp, optTrimmed(body.Reason), uid).Scan(&id); qErr != nil {
			return qErr
		}
		_, nErr := tx.Exec(ctx, `SELECT pg_notify('rate_limit_settings_changed', 'override')`)
		return nErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"id": id.String()})
}

func (h *Handler) deleteRateLimitOverride(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	oid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		tag, dErr := tx.Exec(ctx, `DELETE FROM rate_limit_overrides WHERE id = $1`, oid)
		if dErr != nil {
			return dErr
		}
		if tag.RowsAffected() == 0 {
			return httputil.NotFound("Override not found")
		}
		_, nErr := tx.Exec(ctx, `SELECT pg_notify('rate_limit_settings_changed', 'override')`)
		return nErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listAuthEvents(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	limit := httputil.ParseLimit(r, 50, 200)
	ctx := r.Context()
	var items []map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		rows, qErr := tx.Query(ctx, `
			SELECT id, user_id, event_type, platform, network_class, device_class, failure_reason, created_at
			FROM auth_events
			ORDER BY created_at DESC
			LIMIT $1
		`, limit)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0, limit)
		for rows.Next() {
			var id uuid.UUID
			var eUID pgtype.UUID
			var evType, plat, netCls string
			var devCls, failReason pgtype.Text
			var createdAt time.Time
			if sErr := rows.Scan(&id, &eUID, &evType, &plat, &netCls, &devCls, &failReason, &createdAt); sErr != nil {
				return sErr
			}
			items = append(items, map[string]any{
				"id": id.String(), "user_id": nullableUUID(eUID), "event_type": evType, "platform": plat,
				"network_class": netCls, "device_class": nullableText(devCls), "failure_reason": nullableText(failReason),
				"created_at": createdAt.UTC().Format(time.RFC3339Nano),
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

func (h *Handler) getAuthStats(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var stats map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var total, logins, failures, reuse int64
		if qErr := tx.QueryRow(ctx, `
			SELECT
				COUNT(*)::bigint,
				COUNT(*) FILTER (WHERE event_type = 'LOGIN_SUCCESS')::bigint,
				COUNT(*) FILTER (WHERE event_type = 'LOGIN_FAILED')::bigint,
				COUNT(*) FILTER (WHERE event_type = 'REUSE_DETECTED')::bigint
			FROM auth_events
			WHERE created_at >= now() - interval '24 hours'
		`).Scan(&total, &logins, &failures, &reuse); qErr != nil {
			return qErr
		}
		stats = map[string]any{"total_24h": total, "login_success_24h": logins, "login_failed_24h": failures, "reuse_detected_24h": reuse}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, stats)
}

func (h *Handler) queueMonitoring(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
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
		var pending, processing, done, dead int64
		if qErr := tx.QueryRow(ctx, `
			SELECT
				COUNT(*) FILTER (WHERE status = 'PENDING')::bigint,
				COUNT(*) FILTER (WHERE status = 'PROCESSING')::bigint,
				COUNT(*) FILTER (WHERE status = 'COMPLETED')::bigint,
				COUNT(*) FILTER (WHERE status = 'DEAD_LETTER')::bigint
			FROM notification_jobs
		`).Scan(&pending, &processing, &done, &dead); qErr != nil {
			return qErr
		}
		resp = map[string]any{"pending": pending, "processing": processing, "completed": done, "dead_letter": dead}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) queueDeadLetters(w http.ResponseWriter, r *http.Request) {
	h.queryQueueJobs(w, r, "DEAD_LETTER")
}

func (h *Handler) queueJobs(w http.ResponseWriter, r *http.Request) {
	h.queryQueueJobs(w, r, strings.TrimSpace(r.URL.Query().Get("status")))
}

func (h *Handler) queryQueueJobs(w http.ResponseWriter, r *http.Request, statusFilter string) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	limit := httputil.ParseLimit(r, 50, 200)
	ctx := r.Context()
	var items []map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		q := `SELECT id, status::text, priority, attempt_count, last_error, available_at, created_at FROM notification_jobs`
		args := []any{limit}
		if statusFilter != "" {
			q += ` WHERE status::text = $2`
			args = append(args, statusFilter)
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
			var st, prio string
			var attempts int32
			var lastErr pgtype.Text
			var nextRun, createdAt time.Time
			if sErr := rows.Scan(&id, &st, &prio, &attempts, &lastErr, &nextRun, &createdAt); sErr != nil {
				return sErr
			}
			items = append(items, map[string]any{
				"id": id.String(), "status": st, "priority": prio, "attempts": attempts,
				"last_error": nullableText(lastErr), "next_run_at": nextRun.UTC().Format(time.RFC3339Nano),
				"created_at": createdAt.UTC().Format(time.RFC3339Nano),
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

func (h *Handler) queueJobByID(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	jid, err := httputil.ParseUUIDParam(r, "id")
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
		var st, prio, payloadRaw string
		var attempts int32
		var lastErr pgtype.Text
		var nextRun, createdAt time.Time
		if qErr := tx.QueryRow(ctx, `SELECT status::text, priority, attempt_count, last_error, payload::text, available_at, created_at FROM notification_jobs WHERE id = $1`, jid).
			Scan(&st, &prio, &attempts, &lastErr, &payloadRaw, &nextRun, &createdAt); qErr != nil {
			if errors.Is(qErr, pgx.ErrNoRows) {
				return httputil.NotFound("Job not found")
			}
			return qErr
		}
		var payload any
		_ = json.Unmarshal([]byte(payloadRaw), &payload)
		resp = map[string]any{
			"id": jid.String(), "status": st, "priority": prio, "attempts": attempts,
			"last_error": nullableText(lastErr), "payload": payload,
			"next_run_at": nextRun.UTC().Format(time.RFC3339Nano), "created_at": createdAt.UTC().Format(time.RFC3339Nano),
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) queueReplayDeadLetter(w http.ResponseWriter, r *http.Request) {
	h.requeueJob(w, r, true)
}

func (h *Handler) queueRetryJob(w http.ResponseWriter, r *http.Request) {
	h.requeueJob(w, r, false)
}

func (h *Handler) requeueJob(w http.ResponseWriter, r *http.Request, deadLetterOnly bool) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	jid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		sqlStr := `UPDATE notification_jobs SET status = 'PENDING', attempt_count = 0, available_at = now(), updated_at = now() WHERE id = $1`
		if deadLetterOnly {
			sqlStr += ` AND status = 'DEAD_LETTER'`
		}
		tag, uErr := tx.Exec(ctx, sqlStr, jid)
		if uErr != nil {
			return uErr
		}
		if tag.RowsAffected() == 0 {
			return httputil.NotFound("Job not found")
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"id": jid.String(), "status": "PENDING"})
}

func nullableUUID(u pgtype.UUID) any {
	if !u.Valid {
		return nil
	}
	return uuid.UUID(u.Bytes).String()
}

func nullableText(t pgtype.Text) any {
	if !t.Valid {
		return nil
	}
	return t.String
}

func optTrimmed(p *string) pgtype.Text {
	if p == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: strings.TrimSpace(*p), Valid: true}
}

func optUpperTrimmed(p *string) pgtype.Text {
	if p == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: strings.ToUpper(strings.TrimSpace(*p)), Valid: true}
}

func optInt4(p *int32) pgtype.Int4 {
	if p == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: *p, Valid: true}
}
