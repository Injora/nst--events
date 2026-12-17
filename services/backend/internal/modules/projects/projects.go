// Package projects implements /v1/projects/* and /v1/admin/projects/* endpoints.
package projects

import (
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
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

// Handler serves /v1/projects/* and /v1/admin/projects/*.
type Handler struct {
	pool *database.AppPool
}

// NewHandler constructs a projects Handler.
func NewHandler(pool *database.AppPool) *Handler {
	return &Handler{pool: pool}
}

// Routes returns /v1/projects routes.
func (h *Handler) Routes(authn func(http.Handler) http.Handler, optAuthn func(http.Handler) http.Handler) chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.listPublic)
	r.Get("/categories", h.categories)
	r.With(authn).Get("/my", h.listMine)
	r.With(optAuthn).Get("/{slug}", h.getBySlug)
	r.With(authn).Post("/", h.create)
	r.With(authn).Put("/{id}", h.update)
	r.With(authn).Patch("/{id}", h.update)
	r.With(authn).Post("/{id}/publish", h.publish)
	r.With(authn).Post("/{id}/unpublish", h.unpublish)
	r.With(authn).Delete("/{id}", h.delete)
	r.With(authn).Post("/{id}/slug", h.updateSlug)
	r.With(authn).Post("/{id}/like", h.like)
	r.With(authn).Delete("/{id}/like", h.unlike)
	r.With(authn).Post("/{id}/contributors", h.addContributor)
	r.With(optAuthn).Get("/{id}/contributors", h.listContributors)
	r.With(authn).Delete("/{id}/contributors/{contributorId}", h.removeContributor)
	r.With(authn).Post("/contributors/{id}/respond", h.respondContributor)
	r.With(authn).Post("/{id}/report", h.report)
	return r
}

// AdminRoutes returns /v1/admin/projects routes (PLATFORM_ADMIN, FACULTY_ADMIN).
func (h *Handler) AdminRoutes(authn func(http.Handler) http.Handler, authz *middleware.Authorizer) chi.Router {
	r := chi.NewRouter()
	r.Use(authn, authz.RequireRole("PLATFORM_ADMIN", "FACULTY_ADMIN"))
	r.Get("/", h.adminList)
	r.Post("/{id}/moderate", h.adminModerate)
	r.Get("/reports", h.adminReports)
	r.Post("/reports/{reportId}/resolve", h.adminResolveReport)
	return r
}

func (h *Handler) listPublic(w http.ResponseWriter, r *http.Request) {
	limit := httputil.ParseLimit(r, 20, 100)
	ctx := r.Context()
	var items []map[string]any
	err := database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		rows, qErr := tx.Query(ctx, `
			SELECT id, owner_id, title, slug, tagline, category, tags, visibility::text AS status, like_count, created_at
			FROM projects
			WHERE deleted_at IS NULL AND visibility = 'PUBLISHED'
			ORDER BY created_at DESC
			LIMIT $1
		`, limit)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			p, sErr := scanProjectRow(rows)
			if sErr != nil {
				return sErr
			}
			items = append(items, p)
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) categories(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var items []map[string]any
	err := database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		rows, qErr := tx.Query(ctx, `SELECT category, COUNT(*)::bigint FROM projects WHERE deleted_at IS NULL AND visibility = 'PUBLISHED' GROUP BY category ORDER BY category ASC`)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var cat string
			var cnt int64
			if sErr := rows.Scan(&cat, &cnt); sErr != nil {
				return sErr
			}
			items = append(items, map[string]any{"category": cat, "count": cnt})
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) listMine(w http.ResponseWriter, r *http.Request) {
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
		rows, qErr := tx.Query(ctx, `
			SELECT id, owner_id, title, slug, tagline, category, tags, visibility::text AS status, like_count, created_at
			FROM projects
			WHERE owner_id = $1 AND deleted_at IS NULL
			ORDER BY created_at DESC
		`, uid)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			p, sErr := scanProjectRow(rows)
			if sErr != nil {
				return sErr
			}
			items = append(items, p)
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) getBySlug(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(chi.URLParam(r, "slug"))
	ctx := r.Context()
	var resp map[string]any
	err := database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if uid, ok := middleware.UserIDFromContext(ctx); ok {
			if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
				return sErr
			}
		}
		row := tx.QueryRow(ctx, `
			SELECT id, owner_id, title, slug, tagline, category, tags, visibility::text AS status, like_count, created_at
			FROM projects
			WHERE slug = $1 AND deleted_at IS NULL
			LIMIT 1
		`, slug)
		p, sErr := scanProjectRow(row)
		if sErr != nil {
			if errors.Is(sErr, pgx.ErrNoRows) {
				return httputil.NotFound("Project not found")
			}
			return sErr
		}
		resp = p
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Title         string   `json:"title"`
		Tagline       string   `json:"tagline"`
		Description   string   `json:"description"`
		Category      string   `json:"category"`
		Tags          []string `json:"tags"`
		CoverImageURL string   `json:"cover_image_url"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	title := strings.TrimSpace(body.Title)
	tagline := strings.TrimSpace(body.Tagline)
	description := strings.TrimSpace(body.Description)
	if title == "" || tagline == "" || description == "" {
		httputil.HandleError(w, httputil.BadRequest("title, tagline, and description are required"))
		return
	}
	if len(title) > 200 || len(tagline) > 200 || len(description) > 10000 {
		httputil.HandleError(w, httputil.BadRequest("title/tagline (<=200) or description (<=10000) exceeds maximum length"))
		return
	}
	coverURL := strings.TrimSpace(body.CoverImageURL)
	if coverURL != "" {
		if err := httputil.ValidateHTTPURL(coverURL); err != nil {
			httputil.HandleError(w, httputil.BadRequest("invalid cover_image_url: "+err.Error()))
			return
		}
	}
	if body.Category == "" {
		body.Category = "General"
	}
	if body.Tags == nil {
		body.Tags = []string{}
	}
	if len(body.Tags) > 20 {
		httputil.HandleError(w, httputil.BadRequest("tags cannot exceed 20 entries"))
		return
	}
	slug := strings.ToLower(strings.ReplaceAll(title, " ", "-")) + "-" + uuid.New().String()[:6]
	ctx := r.Context()
	var id uuid.UUID
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		return tx.QueryRow(ctx, `
			INSERT INTO projects (owner_id, title, slug, tagline, description, category, tags, cover_image_url, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, now())
			RETURNING id
		`, uid, title, slug, tagline, description, body.Category, body.Tags, coverURL).Scan(&id)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"id": id.String(), "slug": slug, "status": "DRAFT"})
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	pid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Title       *string `json:"title"`
		Tagline     *string `json:"tagline"`
		Description *string `json:"description"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		tag, uErr := tx.Exec(ctx, `
			UPDATE projects SET title = COALESCE($3, title), tagline = COALESCE($4, tagline), description = COALESCE($5, description), updated_at = now()
			WHERE id = $1 AND owner_id = $2 AND deleted_at IS NULL
		`, pid, uid, optText(body.Title), optText(body.Tagline), optText(body.Description))
		if uErr != nil {
			return uErr
		}
		if tag.RowsAffected() == 0 {
			return httputil.NotFound("Project not found or forbidden")
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"id": pid.String(), "status": "updated"})
}

func (h *Handler) publish(w http.ResponseWriter, r *http.Request) {
	h.setProjectStatus(w, r, "PUBLISHED")
}

func (h *Handler) unpublish(w http.ResponseWriter, r *http.Request) {
	h.setProjectStatus(w, r, "DRAFT")
}

func (h *Handler) setProjectStatus(w http.ResponseWriter, r *http.Request, status string) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	pid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		tag, uErr := tx.Exec(ctx, `UPDATE projects SET visibility = $3::"ProjectVisibility", published_at = CASE WHEN $3 = 'PUBLISHED' THEN COALESCE(published_at, now()) ELSE published_at END, updated_at = now() WHERE id = $1 AND owner_id = $2 AND deleted_at IS NULL`, pid, uid, status)
		if uErr != nil {
			return uErr
		}
		if tag.RowsAffected() == 0 {
			return httputil.NotFound("Project not found or forbidden")
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"id": pid.String(), "status": status})
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	pid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		tag, dErr := tx.Exec(ctx, `UPDATE projects SET deleted_at = now(), updated_at = now() WHERE id = $1 AND owner_id = $2 AND deleted_at IS NULL`, pid, uid)
		if dErr != nil {
			return dErr
		}
		if tag.RowsAffected() == 0 {
			return httputil.NotFound("Project not found or forbidden")
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) updateSlug(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	pid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Slug string `json:"slug"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	slug := strings.TrimSpace(strings.ToLower(body.Slug))
	if slug == "" {
		httputil.HandleError(w, httputil.BadRequest("slug is required"))
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		tag, uErr := tx.Exec(ctx, `UPDATE projects SET slug = $3, updated_at = now() WHERE id = $1 AND owner_id = $2 AND deleted_at IS NULL`, pid, uid, slug)
		if uErr != nil {
			return uErr
		}
		if tag.RowsAffected() == 0 {
			return httputil.NotFound("Project not found or forbidden")
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"slug": slug})
}

func (h *Handler) like(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	pid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		_, iErr := tx.Exec(ctx, `INSERT INTO project_likes (project_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, pid, uid)
		return iErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"liked": true})
}

func (h *Handler) unlike(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	pid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		_, dErr := tx.Exec(ctx, `DELETE FROM project_likes WHERE project_id = $1 AND user_id = $2`, pid, uid)
		return dErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) addContributor(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	pid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Email string `json:"email"`
		Role  string `json:"role"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	if strings.TrimSpace(body.Email) == "" || strings.TrimSpace(body.Role) == "" {
		httputil.HandleError(w, httputil.BadRequest("email and role are required"))
		return
	}
	ctx := r.Context()
	var cid uuid.UUID
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var ownerID uuid.UUID
		if qErr := tx.QueryRow(ctx, `SELECT owner_id FROM projects WHERE id = $1 AND deleted_at IS NULL`, pid).Scan(&ownerID); qErr != nil {
			return httputil.NotFound("Project not found")
		}
		if ownerID != uid {
			return httputil.Forbidden("Only project owner can invite contributors")
		}
		return tx.QueryRow(ctx, `
			INSERT INTO project_contributors (project_id, invited_email, role, updated_at)
			VALUES ($1, $2, $3, now())
			RETURNING id
		`, pid, strings.TrimSpace(strings.ToLower(body.Email)), strings.TrimSpace(body.Role)).Scan(&cid)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"id": cid.String(), "status": "PENDING"})
}

func (h *Handler) listContributors(w http.ResponseWriter, r *http.Request) {
	pid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var items []map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if uid, ok := middleware.UserIDFromContext(ctx); ok {
			if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
				return sErr
			}
		}
		rows, qErr := tx.Query(ctx, `SELECT id, user_id, invited_email, role, status::text FROM project_contributors WHERE project_id = $1`, pid)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id uuid.UUID
			var cUID pgtype.UUID
			var email pgtype.Text
			var role, status string
			if sErr := rows.Scan(&id, &cUID, &email, &role, &status); sErr != nil {
				return sErr
			}
			var u any
			if cUID.Valid {
				u = uuid.UUID(cUID.Bytes).String()
			}
			var em any
			if email.Valid {
				em = email.String
			}
			items = append(items, map[string]any{"id": id.String(), "user_id": u, "invited_email": em, "role": role, "status": status})
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) removeContributor(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	pid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	cid, err := httputil.ParseUUIDParam(r, "contributorId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var ownerID uuid.UUID
		if qErr := tx.QueryRow(ctx, `SELECT owner_id FROM projects WHERE id = $1 AND deleted_at IS NULL`, pid).Scan(&ownerID); qErr != nil {
			return httputil.NotFound("Project not found")
		}
		if ownerID != uid {
			return httputil.Forbidden("Only project owner can remove contributors")
		}
		tag, dErr := tx.Exec(ctx, `DELETE FROM project_contributors WHERE id = $1 AND project_id = $2`, cid, pid)
		if dErr != nil {
			return dErr
		}
		if tag.RowsAffected() == 0 {
			return httputil.NotFound("Contributor not found")
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) respondContributor(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	cid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Action string `json:"action"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	target := "DECLINED"
	if body.Action == "ACCEPT" {
		target = "ACCEPTED"
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		tag, uErr := tx.Exec(ctx, `UPDATE project_contributors SET status = $3::"ContributorStatus", user_id = $2, updated_at = now() WHERE id = $1`, cid, uid, target)
		if uErr != nil {
			return uErr
		}
		if tag.RowsAffected() == 0 {
			return httputil.NotFound("Contributor invitation not found")
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"id": cid.String(), "status": target})
}

func isValidReportReason(reason string) bool {
	switch reason {
	case "PLAGIARISM", "SPAM", "ABUSIVE", "VOTE_MANIPULATION", "MALICIOUS_LINKS", "IP_PRIVACY", "OTHER":
		return true
	default:
		return false
	}
}

func (h *Handler) report(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	pid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Reason  string  `json:"reason"`
		Details *string `json:"details"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	reason := strings.ToUpper(strings.TrimSpace(body.Reason))
	if !isValidReportReason(reason) {
		httputil.HandleError(w, httputil.BadRequest("reason must be one of PLAGIARISM, SPAM, ABUSIVE, VOTE_MANIPULATION, MALICIOUS_LINKS, IP_PRIVACY, OTHER"))
		return
	}
	if body.Details != nil && len(strings.TrimSpace(*body.Details)) > 2000 {
		httputil.HandleError(w, httputil.BadRequest("details must not exceed 2000 characters"))
		return
	}
	ctx := r.Context()
	var rid uuid.UUID
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var exists bool
		if pErr := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM projects WHERE id = $1 AND deleted_at IS NULL AND visibility = 'PUBLISHED')`, pid).Scan(&exists); pErr != nil {
			return pErr
		}
		if !exists {
			return httputil.NotFound("Project not found")
		}
		rid = uuid.New()
		_, iErr := tx.Exec(ctx, `
			INSERT INTO project_reports (id, project_id, reporter_id, reason, details)
			VALUES ($1, $2, $3, $4::"ReportReason", $5)
		`, rid, pid, uid, reason, optText(body.Details))
		return iErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"id": rid.String(), "status": "PENDING"})
}

func (h *Handler) adminList(w http.ResponseWriter, r *http.Request) {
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
			SELECT id, owner_id, title, slug, tagline, category, tags, visibility::text AS status, like_count, created_at
			FROM projects WHERE deleted_at IS NULL ORDER BY created_at DESC LIMIT $1
		`, limit)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			p, sErr := scanProjectRow(rows)
			if sErr != nil {
				return sErr
			}
			items = append(items, p)
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) adminModerate(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	pid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Status string `json:"status"`
		Action string `json:"action"`
		Reason string `json:"reason"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	rawAction := strings.ToUpper(strings.TrimSpace(body.Action))
	if rawAction == "" {
		rawAction = strings.ToUpper(strings.TrimSpace(body.Status))
	}
	var targetVisibility, modAction string
	switch rawAction {
	case "HIDE", "UNPUBLISHED", "REJECTED":
		targetVisibility, modAction = "UNPUBLISHED", "HIDE"
	case "RESTORE", "PUBLISHED", "APPROVED":
		targetVisibility, modAction = "PUBLISHED", "RESTORE"
	case "REMOVE", "REMOVED":
		targetVisibility, modAction = "REMOVED", "REMOVE"
	default:
		httputil.HandleError(w, httputil.BadRequest("invalid moderation action or status"))
		return
	}
	reason := strings.TrimSpace(body.Reason)
	if reason == "" {
		reason = "Admin moderation: " + modAction
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		tag, uErr := tx.Exec(ctx, `UPDATE projects SET visibility = $2::"ProjectVisibility", updated_at = now() WHERE id = $1 AND deleted_at IS NULL`, pid, targetVisibility)
		if uErr != nil {
			return uErr
		}
		if tag.RowsAffected() == 0 {
			return httputil.NotFound("Project not found")
		}
		if _, aErr := tx.Exec(ctx, `
			INSERT INTO project_moderation_actions (id, project_id, actor_id, action, reason)
			VALUES (gen_random_uuid(), $1, $2, $3::"ModerationActionType", $4)
		`, pid, uid, modAction, reason); aErr != nil {
			return aErr
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"id": pid.String(), "visibility": targetVisibility, "action": modAction})
}

func (h *Handler) adminReports(w http.ResponseWriter, r *http.Request) {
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
		rows, qErr := tx.Query(ctx, `SELECT id, project_id, reason::text, status::text, created_at FROM project_reports ORDER BY created_at DESC LIMIT 100`)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id, pid uuid.UUID
			var reason, status string
			var createdAt time.Time
			if sErr := rows.Scan(&id, &pid, &reason, &status, &createdAt); sErr != nil {
				return sErr
			}
			items = append(items, map[string]any{"id": id.String(), "project_id": pid.String(), "reason": reason, "status": status, "created_at": createdAt.UTC().Format(time.RFC3339Nano)})
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) adminResolveReport(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	rid, err := httputil.ParseUUIDParam(r, "reportId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Status          string  `json:"status"`
		ResolutionNotes *string `json:"resolution_notes"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	if body.Status == "" {
		body.Status = "RESOLVED"
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		tag, uErr := tx.Exec(ctx, `UPDATE project_reports SET status = $2::"ReportStatus", resolution_notes = $3, resolved_by_id = $4, resolved_at = now() WHERE id = $1`, rid, body.Status, optText(body.ResolutionNotes), uid)
		if uErr != nil {
			return uErr
		}
		if tag.RowsAffected() == 0 {
			return httputil.NotFound("Report not found")
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"id": rid.String(), "status": body.Status})
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanProjectRow(r rowScanner) (map[string]any, error) {
	var id, ownerID uuid.UUID
	var title, slug, tagline, category, status string
	var tags []string
	var likesCount int32
	var createdAt time.Time
	if err := r.Scan(&id, &ownerID, &title, &slug, &tagline, &category, &tags, &status, &likesCount, &createdAt); err != nil {
		return nil, err
	}
	return map[string]any{
		"id": id.String(), "owner_id": ownerID.String(), "title": title, "slug": slug,
		"tagline": tagline, "category": category, "tags": tags, "status": status,
		"likes_count": likesCount, "created_at": createdAt.UTC().Format(time.RFC3339Nano),
	}, nil
}

func optText(p *string) pgtype.Text {
	if p == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *p, Valid: true}
}
