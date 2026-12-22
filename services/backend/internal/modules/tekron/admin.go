package tekron

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nst-sdc/nst--events/services/backend/internal/auth"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/httputil"
)

const maxImportBytes = 2 * 1024 * 1024

// withAdmin runs fn as the signed-in campus user after confirming Tekron staff access. The same
// is_tekron_admin() check backs the table policies.
func (h *Handler) withAdmin(r *http.Request, fn func(ctx context.Context, tx pgx.Tx) error) error {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		return err
	}
	ctx := r.Context()
	return database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var allowed bool
		if qErr := tx.QueryRow(ctx, `SELECT is_tekron_admin()`).Scan(&allowed); qErr != nil {
			return qErr
		}
		if !allowed {
			return httputil.Forbidden("Tekron admin needs a platform, faculty or club admin account")
		}
		return fn(ctx, tx)
	})
}

func (h *Handler) adminListEvents(w http.ResponseWriter, r *http.Request) {
	type adminEvent struct {
		event
		RegistrationCount int `json:"registration_count"`
	}
	events := []adminEvent{}
	err := h.withAdmin(r, func(ctx context.Context, tx pgx.Tx) error {
		rows, qErr := tx.Query(ctx, `
			SELECT e.id, e.title, e.slug, e.description, e.venue, e.start_time, e.end_time,
			       e.unstop_url, e.submission_instructions, e.status,
			       (SELECT count(*) FROM tekron_registrations r WHERE r.tekron_event_id = e.id)
			FROM tekron_events e
			ORDER BY e.start_time, e.title
		`)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		for rows.Next() {
			var e adminEvent
			if sErr := rows.Scan(append(e.fields(), &e.RegistrationCount)...); sErr != nil {
				return sErr
			}
			events = append(events, e)
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": events})
}

func (h *Handler) adminListEmails(w http.ResponseWriter, r *http.Request) {
	type emailLog struct {
		ID             string     `json:"id"`
		RecipientEmail string     `json:"recipient_email"`
		Subject        string     `json:"subject"`
		BodyText       *string    `json:"body_text"`
		Status         string     `json:"status"`
		SentAt         *time.Time `json:"sent_at"`
		ErrorMessage   *string    `json:"error_message"`
	}
	logs := []emailLog{}
	err := h.withAdmin(r, func(ctx context.Context, tx pgx.Tx) error {
		rows, qErr := tx.Query(ctx, `
			SELECT id, recipient_email, subject, body_text, status, sent_at, error_message
			FROM tekron_email_logs
			ORDER BY created_at DESC, recipient_email
			LIMIT $1
		`, httputil.ParseLimit(r, 50, 200))
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		for rows.Next() {
			var l emailLog
			if sErr := rows.Scan(&l.ID, &l.RecipientEmail, &l.Subject, &l.BodyText, &l.Status, &l.SentAt, &l.ErrorMessage); sErr != nil {
				return sErr
			}
			logs = append(logs, l)
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": logs})
}

func (h *Handler) importRegistrations(w http.ResponseWriter, r *http.Request) {
	eventID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	// Reject non-staff before reading the upload.
	if aErr := h.withAdmin(r, func(context.Context, pgx.Tx) error { return nil }); aErr != nil {
		httputil.HandleError(w, aErr)
		return
	}
	if pErr := r.ParseMultipartForm(maxImportBytes); pErr != nil {
		httputil.HandleError(w, httputil.BadRequest("Upload a CSV file of up to 2 MB"))
		return
	}
	f, _, err := r.FormFile("file")
	if err != nil {
		httputil.HandleError(w, httputil.BadRequest("Choose a CSV file to import"))
		return
	}
	defer func() { _ = f.Close() }()
	parsed, err := parseRegistrations(f)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}

	var added, emailsQueued int
	err = h.withAdmin(r, func(ctx context.Context, tx pgx.Tx) error {
		var exists bool
		if qErr := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM tekron_events WHERE id = $1)`, eventID).Scan(&exists); qErr != nil {
			return qErr
		}
		if !exists {
			return httputil.NotFound("Tekron event not found")
		}
		var iErr error
		added, emailsQueued, iErr = saveImport(ctx, tx, eventID, parsed.rows)
		return iErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	h.mailer.Notify()

	invalidLines := parsed.invalidLines
	if len(invalidLines) > 20 {
		invalidLines = invalidLines[:20]
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"total_rows":    parsed.total,
		"added":         added,
		"duplicates":    len(parsed.rows) - added + parsed.repeated,
		"invalid_rows":  len(parsed.invalidLines),
		"invalid_lines": append([]int{}, invalidLines...),
		"emails_queued": emailsQueued,
	})
}

// saveImport upserts registrations, pre-fills profiles and queues one welcome email per new address.
func saveImport(ctx context.Context, tx pgx.Tx, eventID uuid.UUID, rows []importRow) (added, emailsQueued int, err error) {
	if len(rows) == 0 {
		return 0, 0, nil
	}
	cols := make([][]string, 6)
	for _, row := range rows {
		for i, v := range []string{row.email, row.name, row.phone, row.college, row.team, row.regID} {
			cols[i] = append(cols[i], v)
		}
	}
	emails, names, phones, colleges, teams, regIDs := cols[0], cols[1], cols[2], cols[3], cols[4], cols[5]

	// xmax = 0 only for rows this statement inserted, which separates new from existing registrations.
	if err = tx.QueryRow(ctx, `
		WITH upserted AS (
			INSERT INTO tekron_registrations (tekron_event_id, email, team_name, unstop_registration_id, source, status, imported_at)
			SELECT $1, t.email, nullif(t.team, ''), nullif(t.reg_id, ''), 'unstop_csv', 'registered', now()
			FROM unnest($2::text[], $3::text[], $4::text[]) AS t(email, team, reg_id)
			ON CONFLICT (tekron_event_id, email) DO UPDATE SET
				team_name = coalesce(EXCLUDED.team_name, tekron_registrations.team_name),
				unstop_registration_id = coalesce(EXCLUDED.unstop_registration_id, tekron_registrations.unstop_registration_id),
				source = 'unstop_csv', status = 'registered', imported_at = now()
			RETURNING (xmax = 0) AS inserted
		)
		SELECT count(*) FILTER (WHERE inserted) FROM upserted
	`, eventID, emails, teams, regIDs).Scan(&added); err != nil {
		return 0, 0, err
	}

	if _, err = tx.Exec(ctx, `
		INSERT INTO tekron_profiles (email, name, phone, college)
		SELECT t.email, nullif(t.name, ''), nullif(t.phone, ''), nullif(t.college, '')
		FROM unnest($1::text[], $2::text[], $3::text[], $4::text[]) AS t(email, name, phone, college)
		ON CONFLICT (email) DO UPDATE SET
			name = coalesce(tekron_profiles.name, EXCLUDED.name),
			phone = coalesce(tekron_profiles.phone, EXCLUDED.phone),
			college = coalesce(tekron_profiles.college, EXCLUDED.college),
			updated_at = now()
		WHERE NOT tekron_profiles.is_onboarded
	`, emails, names, phones, colleges); err != nil {
		return 0, 0, err
	}

	// Re-importing never re-sends; it only retries addresses whose earlier attempt failed.
	tag, err := tx.Exec(ctx, `
		INSERT INTO tekron_email_logs (recipient_email, recipient_name, template, subject)
		SELECT t.email, nullif(t.name, ''), 'welcome', $3
		FROM unnest($1::text[], $2::text[]) AS t(email, name)
		ON CONFLICT (recipient_email, template) DO UPDATE SET status = 'queued', error_message = NULL
		WHERE tekron_email_logs.status = 'failed'
	`, emails, names, welcomeSubject)
	if err != nil {
		return 0, 0, err
	}
	return added, int(tag.RowsAffected()), nil
}

// devAdminLogin signs in the seeded local admin. It exists only when TEKRON_DEV_ADMIN_ID is set, which
// config rejects outside NODE_ENV=development, and only answers loopback clients.
func (h *Handler) devAdminLogin(w http.ResponseWriter, r *http.Request) {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	uid := h.cfg.TekronDevAdminID
	if h.cfg.NodeEnv != "development" || uid == uuid.Nil || !net.ParseIP(host).IsLoopback() {
		httputil.HandleError(w, httputil.NotFound("The requested endpoint does not exist."))
		return
	}
	ctx := r.Context()
	var token string
	err := database.WithUserContext(ctx, h.pool, uid, func(q *sqlc.Queries) error {
		user, qErr := q.GetUserByID(ctx, uid)
		if errors.Is(qErr, pgx.ErrNoRows) {
			return httputil.NotFound("The local admin is missing. Run node scripts/seed-tekron.js")
		}
		if qErr != nil {
			return qErr
		}
		var sErr error
		token, sErr = h.authSvc.JWT().Sign(user.ID, user.SecurityVersion)
		return sErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"access_token": token, "expires_in": auth.AccessTokenTTLSeconds})
}
