// Package tekron implements the Tekron 3.0 inter-college fest hub under /v1/tekron.
//
// Students are identified by an email address verified through a single-use sign-in link and hold a
// tekron_session cookie. They are never campus users, so institutional sign-in rules do not apply here.
package tekron

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/nst-sdc/nst--events/services/backend/internal/auth"
	"github.com/nst-sdc/nst--events/services/backend/internal/config"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/httputil"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

const (
	sessionCookieName = "tekron_session"
	sessionTTL        = 14 * 24 * time.Hour
	signInLinkTTL     = 15 * time.Minute
	// maxPendingLinks caps unexpired sign-in links per address so the form cannot be used to flood an inbox.
	maxPendingLinks = 5
	maxAvatarBytes  = 60 * 1024
)

var phonePattern = regexp.MustCompile(`^\+?[0-9]{7,15}$`)

// Handler serves /v1/tekron endpoints.
type Handler struct {
	pool    *database.AppPool
	cfg     config.Config
	authSvc *auth.Service
	mailer  *Mailer
}

// NewHandler constructs a Tekron Handler.
func NewHandler(pool *database.AppPool, cfg config.Config, authSvc *auth.Service, mailer *Mailer) *Handler {
	return &Handler{pool: pool, cfg: cfg, authSvc: authSvc, mailer: mailer}
}

// Mount registers student and admin routes on r.
func (h *Handler) Mount(r chi.Router, authn func(http.Handler) http.Handler) {
	// The required custom header forces a CORS preflight, which protects the cookie routes from CSRF.
	r.Use(middleware.ValidateClientPlatform)

	r.Get("/events", h.listEvents)
	r.Post("/auth/request-link", h.requestLink)
	r.Post("/auth/verify", h.verifyLink)
	r.Post("/auth/logout", h.logout)
	r.Get("/me", h.me)
	r.Put("/profile", h.saveProfile)
	r.Post("/events/{id}/register", h.register)

	r.Post("/admin/dev-login", h.devAdminLogin)
	r.Group(func(ar chi.Router) {
		ar.Use(authn)
		ar.Get("/admin/events", h.adminListEvents)
		ar.Get("/admin/emails", h.adminListEmails)
		ar.Post("/admin/events/{id}/import", h.importRegistrations)
	})
}

type event struct {
	ID                     string    `json:"id"`
	Title                  string    `json:"title"`
	Slug                   string    `json:"slug"`
	Description            string    `json:"description"`
	Venue                  string    `json:"venue"`
	StartTime              time.Time `json:"start_time"`
	EndTime                time.Time `json:"end_time"`
	UnstopURL              *string   `json:"unstop_url"`
	SubmissionInstructions *string   `json:"submission_instructions"`
	Status                 string    `json:"status"`
}

func (e *event) fields() []any {
	return []any{&e.ID, &e.Title, &e.Slug, &e.Description, &e.Venue, &e.StartTime, &e.EndTime, &e.UnstopURL, &e.SubmissionInstructions, &e.Status}
}

type profile struct {
	Name        *string `json:"name"`
	Age         *int32  `json:"age"`
	Gender      *string `json:"gender"`
	College     *string `json:"college"`
	Phone       *string `json:"phone"`
	AvatarURL   *string `json:"avatar_url"`
	IsOnboarded bool    `json:"is_onboarded"`
}

type registration struct {
	Status               string  `json:"status"`
	Source               string  `json:"source"`
	TeamName             *string `json:"team_name"`
	UnstopRegistrationID *string `json:"unstop_registration_id"`
	Event                event   `json:"event"`
}

func normalizeEmail(raw string) (string, bool) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if email == "" || len(email) > 254 {
		return "", false
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || strings.ContainsAny(email, " \t\r\n\"<>") {
		return "", false
	}
	_, domain, _ := strings.Cut(email, "@")
	return email, strings.Contains(domain, ".")
}

// withStudent runs fn in a transaction whose RLS principal is the signed-in student's email.
func (h *Handler) withStudent(ctx context.Context, email string, fn func(tx pgx.Tx) error) error {
	return database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, err := tx.Exec(ctx, "SELECT set_config('app.tekron_email', $1, true)", email); err != nil {
			return err
		}
		return fn(tx)
	})
}

// studentEmail resolves the tekron_session cookie to a verified email.
func (h *Handler) studentEmail(r *http.Request) (string, error) {
	c, err := r.Cookie(sessionCookieName)
	if err != nil || c.Value == "" {
		return "", httputil.Unauthorized("Sign in to Tekron to continue")
	}
	ctx := r.Context()
	var email string
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		return tx.QueryRow(ctx, `
			SELECT email FROM tekron_auth_tokens
			WHERE token_hash = $1 AND kind = 'session' AND expires_at > now()
		`, auth.HashToken(c.Value)).Scan(&email)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", httputil.Unauthorized("Your Tekron session has expired. Sign in again")
	}
	return email, err
}

func (h *Handler) sessionCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     sessionCookieName,
		Value:    value,
		Path:     "/v1/tekron",
		HttpOnly: true,
		Secure:   !h.cfg.AllowInsecureCookiesLocal,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   maxAge,
	}
}

func (h *Handler) listEvents(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	events := []event{}
	err := database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		rows, qErr := tx.Query(ctx, `
			SELECT id, title, slug, description, venue, start_time, end_time, unstop_url, submission_instructions, status
			FROM tekron_events
			WHERE status = 'published'
			ORDER BY start_time, title
		`)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		for rows.Next() {
			var e event
			if sErr := rows.Scan(e.fields()...); sErr != nil {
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

func (h *Handler) requestLink(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	email, ok := normalizeEmail(body.Email)
	if !ok {
		httputil.HandleError(w, httputil.BadRequest("Enter a valid email address"))
		return
	}
	token, err := auth.GenerateOpaqueToken()
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, dErr := tx.Exec(ctx, `DELETE FROM tekron_auth_tokens WHERE expires_at < now()`); dErr != nil {
			return dErr
		}
		var pending int
		if qErr := tx.QueryRow(ctx, `
			SELECT count(*) FROM tekron_auth_tokens WHERE email = $1 AND kind = 'sign_in_link'
		`, email).Scan(&pending); qErr != nil {
			return qErr
		}
		if pending >= maxPendingLinks {
			return &httputil.DomainError{
				Status: http.StatusTooManyRequests,
				Code:   "TOO_MANY_LINKS",
				Detail: "Too many sign-in links requested. Use the latest email, or try again in 15 minutes",
			}
		}
		_, iErr := tx.Exec(ctx, `
			INSERT INTO tekron_auth_tokens (token_hash, kind, email, expires_at)
			VALUES ($1, 'sign_in_link', $2, $3)
		`, auth.HashToken(token), email, time.Now().Add(signInLinkTTL))
		return iErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	// The token travels in the URL fragment so it never reaches server or proxy logs.
	link := h.cfg.WebAppURL + "/tekron/login#token=" + token
	if sErr := h.mailer.sendSignInLink(ctx, email, link); sErr != nil {
		httputil.HandleError(w, &httputil.DomainError{
			Status: http.StatusServiceUnavailable,
			Code:   "EMAIL_UNAVAILABLE",
			Detail: "The sign-in email could not be sent. Try again in a few minutes",
			Err:    sErr,
		})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) verifyLink(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Token string `json:"token"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	session, err := auth.GenerateOpaqueToken()
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var email string
		dErr := tx.QueryRow(ctx, `
			DELETE FROM tekron_auth_tokens
			WHERE token_hash = $1 AND kind = 'sign_in_link' AND expires_at > now()
			RETURNING email
		`, auth.HashToken(body.Token)).Scan(&email)
		if errors.Is(dErr, pgx.ErrNoRows) {
			return httputil.Unauthorized("This sign-in link has expired or was already used. Request a new one")
		}
		if dErr != nil {
			return dErr
		}
		_, iErr := tx.Exec(ctx, `
			INSERT INTO tekron_auth_tokens (token_hash, kind, email, expires_at)
			VALUES ($1, 'session', $2, $3)
		`, auth.HashToken(session), email, time.Now().Add(sessionTTL))
		return iErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	http.SetCookie(w, h.sessionCookie(session, int(sessionTTL.Seconds())))
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if c, err := r.Cookie(sessionCookieName); err == nil && c.Value != "" {
		dErr := database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
			_, xErr := tx.Exec(ctx, `DELETE FROM tekron_auth_tokens WHERE token_hash = $1`, auth.HashToken(c.Value))
			return xErr
		})
		if dErr != nil {
			httputil.HandleError(w, dErr)
			return
		}
	}
	http.SetCookie(w, h.sessionCookie("", -1))
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	email, err := h.studentEmail(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var p profile
	registrations := []registration{}
	err = h.withStudent(ctx, email, func(tx pgx.Tx) error {
		pErr := tx.QueryRow(ctx, `
			SELECT name, age, gender, college, phone, avatar_url, is_onboarded
			FROM tekron_profiles WHERE email = $1
		`, email).Scan(&p.Name, &p.Age, &p.Gender, &p.College, &p.Phone, &p.AvatarURL, &p.IsOnboarded)
		if pErr != nil && !errors.Is(pErr, pgx.ErrNoRows) {
			return pErr
		}
		rows, qErr := tx.Query(ctx, `
			SELECT r.status, r.source, r.team_name, r.unstop_registration_id,
			       e.id, e.title, e.slug, e.description, e.venue, e.start_time, e.end_time,
			       e.unstop_url, e.submission_instructions, e.status
			FROM tekron_registrations r
			JOIN tekron_events e ON e.id = r.tekron_event_id
			WHERE r.email = $1
			ORDER BY e.start_time, e.title
		`, email)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		for rows.Next() {
			var reg registration
			dest := append([]any{&reg.Status, &reg.Source, &reg.TeamName, &reg.UnstopRegistrationID}, reg.Event.fields()...)
			if sErr := rows.Scan(dest...); sErr != nil {
				return sErr
			}
			registrations = append(registrations, reg)
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"email": email, "profile": p, "registrations": registrations})
}

type profileInput struct {
	Name      string  `json:"name"`
	Age       int32   `json:"age"`
	Gender    string  `json:"gender"`
	College   string  `json:"college"`
	Phone     string  `json:"phone"`
	AvatarURL *string `json:"avatar_url"`
}

// validate normalizes the input in place and reports the first problem in the student's terms.
func (p *profileInput) validate() error {
	p.Name = strings.TrimSpace(p.Name)
	p.College = strings.TrimSpace(p.College)
	p.Phone = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(p.Phone)
	switch {
	case p.Name == "" || utf8.RuneCountInString(p.Name) > 120:
		return httputil.BadRequest("Enter your name (up to 120 characters)")
	case p.Age < 10 || p.Age > 100:
		return httputil.BadRequest("Enter an age between 10 and 100")
	case p.Gender != "female" && p.Gender != "male" && p.Gender != "non_binary" && p.Gender != "undisclosed":
		return httputil.BadRequest("Choose a gender option")
	case p.College == "" || utf8.RuneCountInString(p.College) > 200:
		return httputil.BadRequest("Enter your college (up to 200 characters)")
	case !phonePattern.MatchString(p.Phone):
		return httputil.BadRequest("Enter a phone number with 7 to 15 digits")
	}
	if p.AvatarURL != nil {
		trimmed := strings.TrimSpace(*p.AvatarURL)
		if trimmed == "" {
			p.AvatarURL = nil
			return nil
		}
		p.AvatarURL = &trimmed
		return validateAvatar(trimmed)
	}
	return nil
}

// validateAvatar accepts an https image link or a small inline image produced by the upload control.
// shortcut: uploads live inline in the profile row, move to object storage if pages ever list many avatars.
func validateAvatar(raw string) error {
	if meta, data, ok := strings.Cut(raw, ","); ok && strings.HasPrefix(raw, "data:") {
		if meta != "data:image/jpeg;base64" && meta != "data:image/png;base64" && meta != "data:image/webp;base64" {
			return httputil.BadRequest("Profile picture must be a JPEG, PNG or WebP image")
		}
		decoded, err := base64.StdEncoding.DecodeString(data)
		if err != nil || !strings.HasPrefix(http.DetectContentType(decoded), "image/") {
			return httputil.BadRequest("Profile picture could not be read")
		}
		if len(decoded) > maxAvatarBytes {
			return httputil.BadRequest("Profile picture is too large")
		}
		return nil
	}
	if u, err := url.Parse(raw); err != nil || u.Scheme != "https" || u.Host == "" || len(raw) > 2048 {
		return httputil.BadRequest("Profile picture link must start with https://")
	}
	return nil
}

func (h *Handler) saveProfile(w http.ResponseWriter, r *http.Request) {
	email, err := h.studentEmail(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var in profileInput
	if err := httputil.DecodeJSON(r, &in); err != nil {
		httputil.HandleError(w, err)
		return
	}
	if err := in.validate(); err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = h.withStudent(ctx, email, func(tx pgx.Tx) error {
		_, xErr := tx.Exec(ctx, `
			INSERT INTO tekron_profiles (email, name, age, gender, college, phone, avatar_url, is_onboarded)
			VALUES ($1, $2, $3, $4, $5, $6, $7, true)
			ON CONFLICT (email) DO UPDATE SET
				name = EXCLUDED.name, age = EXCLUDED.age, gender = EXCLUDED.gender, college = EXCLUDED.college,
				phone = EXCLUDED.phone, avatar_url = EXCLUDED.avatar_url, is_onboarded = true, updated_at = now()
		`, email, in.Name, in.Age, in.Gender, in.College, in.Phone, in.AvatarURL)
		return xErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// register records interest when the event registers on Unstop, or a full registration when it does not.
func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	email, err := h.studentEmail(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eventID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = h.withStudent(ctx, email, func(tx pgx.Tx) error {
		var onboarded bool
		if qErr := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM tekron_profiles WHERE email = $1 AND is_onboarded)
		`, email).Scan(&onboarded); qErr != nil {
			return qErr
		}
		if !onboarded {
			return httputil.Conflict("PROFILE_INCOMPLETE", "Complete your Tekron profile first")
		}
		var status string
		qErr := tx.QueryRow(ctx, `
			SELECT CASE WHEN unstop_url IS NULL THEN 'registered' ELSE 'interested' END
			FROM tekron_events WHERE id = $1 AND status = 'published'
		`, eventID).Scan(&status)
		if errors.Is(qErr, pgx.ErrNoRows) {
			return httputil.NotFound("This event is not open for registration")
		}
		if qErr != nil {
			return qErr
		}
		_, xErr := tx.Exec(ctx, `
			INSERT INTO tekron_registrations (tekron_event_id, email, source, status)
			VALUES ($1, $2, 'direct', $3)
			ON CONFLICT (tekron_event_id, email) DO NOTHING
		`, eventID, email, status)
		return xErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
