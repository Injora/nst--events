// Package students implements /v1/students/* public and self-profile endpoints.
package students

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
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
	params := r.URL.Query()
	offset := 0
	if raw := params.Get("offset"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 32)
		if err != nil || n < 0 {
			httputil.HandleError(w, httputil.BadRequest("invalid offset"))
			return
		}
		offset = int(n)
	}
	program := params.Get("program_code")
	if program == "" {
		program = params.Get("program")
	}
	batch := params.Get("graduation_year")
	if batch == "" {
		batch = params.Get("batch")
	}
	var total int
	ctx := r.Context()
	var data json.RawMessage
	err := database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		return tx.QueryRow(ctx, `
		WITH filtered AS (
		 SELECT p.profile_id AS id,p.slug,p.full_name,p.avatar_url,p.headline,p.skills,p.program_code,p.graduation_year,
		  jsonb_build_object('program_name',p.program_name,'program_code',p.program_code,'graduation_year',p.graduation_year) AS academic
		 FROM student_profiles sp CROSS JOIN LATERAL public.lookup_public_student_profile_by_slug(sp.slug) p
		 WHERE sp.directory_listed AND p.directory_listed
		  AND ($1::text='' OR p.full_name ILIKE '%'||$1||'%' OR p.slug ILIKE '%'||$1||'%' OR p.headline ILIKE '%'||$1||'%')
		  AND ($2::text='' OR p.program_code=$2 OR p.program_name=$2)
		  AND ($3::text='' OR p.graduation_year::text=$3)
		  AND ($4::text='' OR $4=ANY(p.skills))
		)
		SELECT count(*),COALESCE((SELECT jsonb_agg(page ORDER BY full_name,id) FROM
		 (SELECT * FROM filtered ORDER BY full_name,id LIMIT $5 OFFSET $6) page),'[]')
		FROM filtered`, strings.TrimSpace(params.Get("search")), program, batch, params.Get("skill"), limit, offset).Scan(&total, &data)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": data, "pagination": map[string]int{"limit": limit, "offset": offset, "total": total}})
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
			var canonical string
			err := tx.QueryRow(ctx, "SELECT canonical_slug FROM public.lookup_student_slug_redirect($1)", slug).Scan(&canonical)
			if errors.Is(err, pgx.ErrNoRows) {
				return httputil.NotFound("Student profile not found")
			}
			if err != nil {
				return err
			}
			resp = map[string]any{"redirect": true, "canonical_slug": canonical}
			return nil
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
		var links, academic, projects, achievements, clubs json.RawMessage
		if err := tx.QueryRow(ctx, `
			SELECT external_links,jsonb_build_object('program_name',program_name,'program_code',program_code,'graduation_year',graduation_year),
			 to_jsonb(ARRAY(SELECT jsonb_build_object('id',p.id,'slug',p.slug,'title',p.title,'tagline',p.tagline,'cover_image_url',p.cover_image_url,'tags',p.tags,'is_featured',ci.is_featured)
			  FROM projects p LEFT JOIN student_profile_curated_items ci ON ci.user_id=$1 AND ci.item_type='PROJECT' AND ci.source_id=p.id::text
			  WHERE p.owner_id=$1 AND p.visibility='PUBLISHED' AND p.deleted_at IS NULL AND COALESCE(ci.is_visible,true) ORDER BY ci.display_order,p.id)),
			 to_jsonb(ARRAY(SELECT jsonb_build_object('id',a.id,'award_title',a.award_title,'award_type',a.award_type,'placement',a.placement,'published_at',a.published_at,'event_title',e.title,'event_slug',e.slug)
			  FROM student_achievements a JOIN events e ON e.id=a.event_id LEFT JOIN student_profile_curated_items ci ON ci.user_id=$1 AND ci.item_type='ACHIEVEMENT' AND ci.source_id=a.id::text
			  WHERE a.user_id=$1 AND a.is_active AND e.visibility='PUBLIC' AND e.state IN ('PUBLISHED','ARCHIVED') AND e.deleted_at IS NULL AND COALESCE(ci.is_visible,true) ORDER BY ci.display_order,a.id)),
			 to_jsonb(ARRAY(SELECT to_jsonb(c) FROM public.lookup_public_student_clubs($1) c LEFT JOIN student_profile_curated_items ci ON ci.user_id=$1 AND ci.item_type='CLUB' AND ci.source_id=c.club_id::text WHERE COALESCE(ci.is_visible,true) ORDER BY ci.display_order,c.club_id))
			FROM public.lookup_public_student_profile_by_slug($2)`, uid, slug).Scan(&links, &academic, &projects, &achievements, &clubs); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		resp["external_links"] = links
		if isSectionVisible(vis, "academic", true) {
			resp["academic"] = academic
		}
		for name, section := range map[string]json.RawMessage{"projects": projects, "achievements": achievements, "clubs": clubs} {
			if isSectionVisible(vis, name, false) {
				resp[name] = section
			}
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
		var user, curated, options json.RawMessage
		if err := tx.QueryRow(ctx, `SELECT jsonb_build_object('id',u.id,'email',u.email,'full_name',u.full_name,'avatar_url',u.avatar_url,
		 'academic_profile',jsonb_build_object('batch',jsonb_build_object('graduation_year',b.graduation_year,'program',jsonb_build_object('name',p.name)))),
		 to_jsonb(ARRAY(SELECT to_jsonb(ci) FROM student_profile_curated_items ci WHERE ci.user_id=u.id ORDER BY ci.display_order,ci.id)),
		 jsonb_build_object('projects',ARRAY(SELECT jsonb_build_object('id',pr.id,'title',pr.title,'slug',pr.slug,'cover_image_url',pr.cover_image_url,'visibility',pr.visibility) FROM projects pr WHERE pr.owner_id=u.id AND pr.deleted_at IS NULL),
		 'achievements',ARRAY(SELECT to_jsonb(a)||jsonb_build_object('event_title',e.title,'event_visibility',e.visibility) FROM student_achievements a JOIN events e ON e.id=a.event_id WHERE a.user_id=u.id AND a.is_active),
		 'clubs',ARRAY(SELECT jsonb_build_object('club_id',c.id,'club_name',c.name,'role',cm.role,'joined_at',cm.joined_at) FROM club_memberships cm JOIN clubs c ON c.id=cm.club_id WHERE cm.user_id=u.id AND cm.deleted_at IS NULL AND c.deleted_at IS NULL))
		 FROM users u LEFT JOIN user_academic_profiles ap ON ap.user_id=u.id LEFT JOIN academic_batches b ON b.id=ap.batch_id LEFT JOIN academic_programs p ON p.id=b.program_id WHERE u.id=$1`, uid).Scan(&user, &curated, &options); err != nil {
			return err
		}
		profile := resp
		resp = map[string]any{"user": user, "profile": profile, "curated_items": curated, "source_options": options}
		for key, value := range profile {
			resp[key] = value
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
		Links     *[]struct {
			Type string `json:"type"`
			URL  string `json:"url"`
		} `json:"external_links"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var links *string
		if body.Links != nil {
			if len(*body.Links) > 20 {
				return httputil.BadRequest("too many links")
			}
			for _, link := range *body.Links {
				if len(link.URL) > 2048 || httputil.ValidateHTTPURL(link.URL) != nil {
					return httputil.BadRequest("invalid external link")
				}
			}
			raw, err := json.Marshal(body.Links)
			if err != nil {
				return err
			}
			s := string(raw)
			links = &s
		}
		tag, uErr := tx.Exec(ctx, `
			UPDATE student_profiles
			SET headline = COALESCE($2, headline),
				bio = COALESCE($3, bio),
				skills = COALESCE($4, skills),
				interests = COALESCE($5, interests),
				external_links=COALESCE($6::text::jsonb,external_links),
				updated_at = now()
			WHERE user_id = $1
		`, uid, optText(body.Headline), optText(body.Bio), body.Skills, body.Interests, links)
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
	var item json.RawMessage
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Items []struct {
			EntityType string `json:"entity_type"`
			EntityID   string `json:"entity_id"`
			Pinned     bool   `json:"is_pinned"`
			Order      int32  `json:"display_order"`
		} `json:"items"`
		ItemType string `json:"item_type"`
		SourceID string `json:"source_id"`
		Visible  *bool  `json:"is_visible"`
		Featured *bool  `json:"is_featured"`
		Order    *int32 `json:"display_order"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if body.Items != nil {
			if len(body.Items) != 1 || body.ItemType != "" {
				return httputil.BadRequest("send one curation item per request")
			}
			it := body.Items[0]
			body.ItemType, body.SourceID, body.Featured, body.Order = it.EntityType, it.EntityID, &it.Pinned, &it.Order
		}
		kind := strings.ToUpper(strings.TrimSpace(body.ItemType))
		source := strings.TrimSpace(body.SourceID)
		switch kind {
		case "PROJECT", "ACHIEVEMENT", "CLUB", "LINK":
		default:
			return httputil.BadRequest("invalid item_type")
		}
		if source == "" || len(source) > 2048 || (body.Order != nil && *body.Order < 0) {
			return httputil.BadRequest("invalid source_id or display_order")
		}
		if kind != "LINK" {
			if _, err := uuid.Parse(source); err != nil {
				return httputil.BadRequest("invalid source_id")
			}
		}
		return tx.QueryRow(ctx, `
			INSERT INTO student_profile_curated_items (id,user_id,item_type,source_id,is_visible,is_featured,display_order,updated_at)
			VALUES (gen_random_uuid(),$1,$2::"ProfileItemType",$3,COALESCE($4::boolean,true),COALESCE($5::boolean,false),COALESCE($6::integer,0),now())
			ON CONFLICT (user_id,item_type,source_id) DO UPDATE SET
				is_visible=COALESCE($4,student_profile_curated_items.is_visible),
				is_featured=COALESCE($5,student_profile_curated_items.is_featured),
				display_order=COALESCE($6,student_profile_curated_items.display_order), updated_at=now()
			RETURNING to_jsonb(student_profile_curated_items)
		`, uid, kind, source, body.Visible, body.Featured, body.Order).Scan(&item)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"message": "updated", "curated_item": item})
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
		var previous string
		if err := tx.QueryRow(ctx, "SELECT slug FROM student_profiles WHERE user_id=$1 FOR UPDATE", uid).Scan(&previous); err != nil {
			return err
		}
		if previous == slug {
			return nil
		}
		var taken bool
		if err := tx.QueryRow(ctx, "SELECT public.is_student_slug_taken($1)", slug).Scan(&taken); err != nil {
			return err
		}
		if taken {
			return httputil.BadRequest("slug already taken")
		}
		if _, err := tx.Exec(ctx, "INSERT INTO student_slug_history (user_id,slug) VALUES ($1,$2)", uid, previous); err != nil {
			return err
		}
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
