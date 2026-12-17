// Package students implements /v1/students/* public and self-profile endpoints.
package students

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/httputil"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

var handleRegex = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{2,38}[a-z0-9]$`)

// Handler serves /v1/students/*.
type Handler struct {
	pool *database.AppPool
}

// NewHandler constructs a students Handler.
func NewHandler(pool *database.AppPool) *Handler {
	return &Handler{pool: pool}
}

// Routes returns /v1/students routes.
func (h *Handler) Routes(authn func(http.Handler) http.Handler, optAuthn ...func(http.Handler) http.Handler) chi.Router {
	r := chi.NewRouter()
	pub := func(next http.Handler) http.Handler { return next }
	if len(optAuthn) > 0 && optAuthn[0] != nil {
		pub = optAuthn[0]
	}
	r.With(pub).Get("/", h.listDirectory)
	r.With(authn).Get("/me/profile", h.getMe)
	r.With(authn).Patch("/me/profile", h.updateMe)
	r.With(authn).Patch("/me/visibility", h.updateVisibility)
	r.With(authn).Post("/me/curation", h.updateCuration)
	r.With(authn).Post("/me/handle", h.claimHandle)
	r.With(pub).Get("/{slug}", h.getBySlug)
	return r
}

func isSectionVisible(vis map[string]bool, key string, defaultVal bool) bool {
	if vis == nil {
		return defaultVal
	}
	v, ok := vis[key]
	if !ok {
		return defaultVal
	}
	return v
}

func (h *Handler) listDirectory(w http.ResponseWriter, r *http.Request) {
	limit := httputil.ParseLimit(r, 24, 100)
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	ctx := r.Context()
	callerUID, hasCaller := middleware.UserIDFromContext(ctx)

	var items []map[string]any
	err := database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		isAdmin := false
		if hasCaller {
			var callerRole string
			if rErr := tx.QueryRow(ctx, `SELECT global_role::text FROM users WHERE id = $1 AND deleted_at IS NULL`, callerUID).Scan(&callerRole); rErr == nil {
				isAdmin = callerRole == "PLATFORM_ADMIN" || callerRole == "FACULTY_ADMIN"
			}
		}
		q := `
			SELECT sp.id, sp.user_id, sp.slug, sp.headline, sp.skills, sp.section_visibility::text, u.full_name, u.avatar_url
			FROM student_profiles sp
			JOIN users u ON u.id = sp.user_id
			WHERE sp.directory_listed = true AND u.deleted_at IS NULL
		`
		args := []any{limit}
		if search != "" {
			if isAdmin {
				q += ` AND (u.full_name ILIKE $2 OR sp.slug ILIKE $2 OR sp.headline ILIKE $2)`
			} else {
				q += ` AND (u.full_name ILIKE $2 OR sp.slug ILIKE $2 OR (COALESCE((sp.section_visibility->>'bio')::boolean, false) = true AND sp.headline ILIKE $2))`
			}
			args = append(args, "%"+search+"%")
		}
		q += ` ORDER BY u.full_name ASC LIMIT $1`
		rows, qErr := tx.Query(ctx, q, args...)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id, uid uuid.UUID
			var slug, fullName, visRaw string
			var headline, avatar pgtype.Text
			var skills []string
			if sErr := rows.Scan(&id, &uid, &slug, &headline, &skills, &visRaw, &fullName, &avatar); sErr != nil {
				return sErr
			}
			var vis map[string]bool
			_ = json.Unmarshal([]byte(visRaw), &vis)
			canSeeAll := isAdmin || (hasCaller && callerUID == uid)
			var outHeadline, outAvatar, outFullName any
			if canSeeAll || isSectionVisible(vis, "bio", false) {
				outHeadline = nullableText(headline)
			}
			if canSeeAll || isSectionVisible(vis, "avatar", true) {
				outAvatar = nullableText(avatar)
			}
			if canSeeAll || isSectionVisible(vis, "identity", true) {
				outFullName = fullName
			}
			outSkills := []string{}
			if canSeeAll || isSectionVisible(vis, "skills", false) {
				outSkills = skills
			}
			items = append(items, map[string]any{
				"id": id.String(), "user_id": uid.String(), "slug": slug,
				"full_name": outFullName, "headline": outHeadline,
				"avatar_url": outAvatar, "skills": outSkills,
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

func (h *Handler) getBySlug(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(strings.ToLower(chi.URLParam(r, "slug")))
	ctx := r.Context()
	callerUID, hasCaller := middleware.UserIDFromContext(ctx)

	var resp map[string]any
	err := database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		isAdmin := false
		if hasCaller {
			var callerRole string
			if rErr := tx.QueryRow(ctx, `SELECT global_role::text FROM users WHERE id = $1 AND deleted_at IS NULL`, callerUID).Scan(&callerRole); rErr == nil {
				isAdmin = callerRole == "PLATFORM_ADMIN" || callerRole == "FACULTY_ADMIN"
			}
		}
		var id, uid uuid.UUID
		var fullName, visRaw string
		var headline, bio, avatar pgtype.Text
		var skills, interests []string
		qErr := tx.QueryRow(ctx, `
			SELECT sp.id, sp.user_id, sp.headline, sp.bio, sp.skills, sp.interests, sp.section_visibility::text, u.full_name, u.avatar_url
			FROM student_profiles sp
			JOIN users u ON u.id = sp.user_id
			WHERE sp.slug = $1 AND u.deleted_at IS NULL
			LIMIT 1
		`, slug).Scan(&id, &uid, &headline, &bio, &skills, &interests, &visRaw, &fullName, &avatar)
		if errors.Is(qErr, pgx.ErrNoRows) {
			return httputil.NotFound("Student profile not found")
		}
		if qErr != nil {
			return qErr
		}
		var vis map[string]bool
		_ = json.Unmarshal([]byte(visRaw), &vis)

		canSeeAll := isAdmin || (hasCaller && callerUID == uid)
		var outHeadline, outBio, outAvatar, outFullName any
		if canSeeAll || isSectionVisible(vis, "bio", false) {
			outHeadline = nullableText(headline)
			outBio = nullableText(bio)
		}
		if canSeeAll || isSectionVisible(vis, "avatar", true) {
			outAvatar = nullableText(avatar)
		}
		if canSeeAll || isSectionVisible(vis, "identity", true) {
			outFullName = fullName
		}
		outSkills := []string{}
		outInterests := []string{}
		if canSeeAll || isSectionVisible(vis, "skills", false) {
			outSkills = skills
			outInterests = interests
		}

		resp = map[string]any{
			"id": id.String(), "user_id": uid.String(), "slug": slug, "full_name": outFullName,
			"avatar_url": outAvatar, "headline": outHeadline, "bio": outBio,
			"skills": outSkills, "interests": outInterests, "section_visibility": vis,
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) getMe(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var resp map[string]any
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var id uuid.UUID
		var slug, visRaw, linksRaw string
		var headline, bio pgtype.Text
		var skills, interests []string
		var listed bool
		var ver int32
		if qErr := tx.QueryRow(ctx, `
			SELECT id, slug, headline, bio, skills, interests, external_links::text, section_visibility::text, directory_listed, settings_version
			FROM student_profiles WHERE user_id = $1 LIMIT 1
		`, uid).Scan(&id, &slug, &headline, &bio, &skills, &interests, &linksRaw, &visRaw, &listed, &ver); qErr != nil {
			if errors.Is(qErr, pgx.ErrNoRows) {
				return httputil.NotFound("Student profile not found")
			}
			return qErr
		}
		var links, vis any
		_ = json.Unmarshal([]byte(linksRaw), &links)
		_ = json.Unmarshal([]byte(visRaw), &vis)
		resp = map[string]any{
			"id": id.String(), "user_id": uid.String(), "slug": slug,
			"headline": nullableText(headline), "bio": nullableText(bio),
			"skills": skills, "interests": interests, "external_links": links,
			"section_visibility": vis, "directory_listed": listed, "settings_version": ver,
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) updateMe(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Headline  *string  `json:"headline"`
		Bio       *string  `json:"bio"`
		Skills    []string `json:"skills"`
		Interests []string `json:"interests"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		tag, uErr := tx.Exec(ctx, `
			UPDATE student_profiles
			SET headline = COALESCE($2, headline),
				bio = COALESCE($3, bio),
				skills = COALESCE($4, skills),
				interests = COALESCE($5, interests),
				updated_at = now()
			WHERE user_id = $1
		`, uid, optText(body.Headline), optText(body.Bio), body.Skills, body.Interests)
		if uErr != nil {
			return uErr
		}
		if tag.RowsAffected() == 0 {
			return httputil.NotFound("Student profile not found")
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"status": "updated"})
}

func (h *Handler) updateVisibility(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		SectionVisibility map[string]bool `json:"section_visibility"`
		DirectoryListed   *bool           `json:"directory_listed"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	var visJSON pgtype.Text
	if body.SectionVisibility != nil {
		raw, _ := json.Marshal(body.SectionVisibility)
		visJSON = pgtype.Text{String: string(raw), Valid: true}
	}
	var dirListed pgtype.Bool
	if body.DirectoryListed != nil {
		dirListed = pgtype.Bool{Bool: *body.DirectoryListed, Valid: true}
	}
	ctx := r.Context()
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		_, uErr := tx.Exec(ctx, `
			UPDATE student_profiles
			SET section_visibility = COALESCE($2::text::jsonb, section_visibility),
				directory_listed = COALESCE($3, directory_listed),
				settings_version = settings_version + 1,
				updated_at = now()
			WHERE user_id = $1
		`, uid, visJSON, dirListed)
		return uErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"status": "updated"})
}

func (h *Handler) updateCuration(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Items []struct {
			EntityType   string `json:"entity_type"`
			EntityID     string `json:"entity_id"`
			IsPinned     bool   `json:"is_pinned"`
			DisplayOrder int32  `json:"display_order"`
		} `json:"items"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, dErr := tx.Exec(ctx, `DELETE FROM student_profile_curated_items WHERE user_id = $1`, uid); dErr != nil {
			return dErr
		}
		for _, it := range body.Items {
			itemType := strings.ToUpper(strings.TrimSpace(it.EntityType))
			switch itemType {
			case "PROJECT", "ACHIEVEMENT", "CLUB", "LINK":
			default:
				return httputil.BadRequest("invalid entity_type; must be PROJECT, ACHIEVEMENT, CLUB, or LINK")
			}
			sourceID := strings.TrimSpace(it.EntityID)
			if sourceID == "" {
				return httputil.BadRequest("invalid entity_id")
			}
			if _, iErr := tx.Exec(ctx, `
				INSERT INTO student_profile_curated_items (id, user_id, item_type, source_id, is_visible, is_featured, display_order, updated_at)
				VALUES (gen_random_uuid(), $1, $2::"ProfileItemType", $3, true, $4, $5, now())
			`, uid, itemType, sourceID, it.IsPinned, it.DisplayOrder); iErr != nil {
				return iErr
			}
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"status": "updated", "count": len(body.Items)})
}

func (h *Handler) claimHandle(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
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
	if !handleRegex.MatchString(slug) {
		httputil.HandleError(w, httputil.BadRequest("Invalid slug format"))
		return
	}
	ctx := r.Context()
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		_, uErr := tx.Exec(ctx, `UPDATE student_profiles SET slug = $2, updated_at = now() WHERE user_id = $1`, uid, slug)
		return uErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"slug": slug})
}

func nullableText(t pgtype.Text) any {
	if !t.Valid {
		return nil
	}
	return t.String
}

func optText(p *string) pgtype.Text {
	if p == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *p, Valid: true}
}
