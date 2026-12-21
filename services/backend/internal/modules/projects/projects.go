// Package projects implements /v1/projects/* and /v1/admin/projects/* endpoints.
package projects

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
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
	limit := httputil.ParseLimit(r, 12, 100)
	page := 1
	if raw := strings.TrimSpace(r.URL.Query().Get("page")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			page = n
		}
	}
	offset := (page - 1) * limit
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	tag := strings.TrimSpace(r.URL.Query().Get("tag"))
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	view := strings.TrimSpace(r.URL.Query().Get("view"))
	ctx := r.Context()
	var items []map[string]any
	var total int64
	err := database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		where := ` WHERE p.deleted_at IS NULL AND p.visibility = 'PUBLISHED'`
		args := []any{}
		idx := 1
		if category != "" {
			where += ` AND p.category = $` + strconv.Itoa(idx)
			args = append(args, category)
			idx++
		}
		if tag != "" {
			where += ` AND $` + strconv.Itoa(idx) + ` = ANY(p.tags)`
			args = append(args, tag)
			idx++
		}
		if search != "" {
			where += ` AND (p.title ILIKE $` + strconv.Itoa(idx) + ` OR p.tagline ILIKE $` + strconv.Itoa(idx) + `)`
			args = append(args, "%"+search+"%")
			idx++
		}
		if cErr := tx.QueryRow(ctx, `SELECT COUNT(*)::bigint FROM projects p`+where, args...).Scan(&total); cErr != nil {
			return cErr
		}
		orderBy := ` ORDER BY p.published_at DESC NULLS LAST, p.created_at DESC,p.id DESC`
		if view == "most_liked" || view == "trending" {
			orderBy = ` ORDER BY p.like_count DESC, p.created_at DESC,p.id DESC`
		}
		q := `
			SELECT p.id, p.owner_id, p.title, p.slug, p.tagline, p.category, p.tags,
				p.visibility::text AS status, p.like_count, p.view_count, p.cover_image_url,
				p.development_status::text, p.created_at,
				u.full_name, u.avatar_url,p.project_type::text,p.published_at
			FROM projects p
			LEFT JOIN users u ON u.id = p.owner_id
		` + where + orderBy + ` LIMIT $` + strconv.Itoa(idx) + ` OFFSET $` + strconv.Itoa(idx+1)
		args = append(args, limit, offset)
		rows, qErr := tx.Query(ctx, q, args...)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id, ownerID uuid.UUID
			var title, slug, tagline, cat, status, coverURL, devStatus string
			var tags []string
			var likesCount, viewCount int32
			var createdAt time.Time
			var ownerName, ownerAvatar pgtype.Text
			var projectType string
			var publishedAt *time.Time
			if sErr := rows.Scan(&id, &ownerID, &title, &slug, &tagline, &cat, &tags, &status, &likesCount, &viewCount, &coverURL, &devStatus, &createdAt, &ownerName, &ownerAvatar, &projectType, &publishedAt); sErr != nil {
				return sErr
			}
			var oName, oAvatar any
			if ownerName.Valid {
				oName = ownerName.String
			}
			if ownerAvatar.Valid {
				oAvatar = ownerAvatar.String
			}
			items = append(items, map[string]any{
				"id":                 id.String(),
				"owner_id":           ownerID.String(),
				"title":              title,
				"slug":               slug,
				"tagline":            tagline,
				"category":           cat,
				"tags":               tags,
				"status":             status,
				"visibility":         status,
				"development_status": devStatus,
				"cover_image_url":    coverURL,
				"like_count":         likesCount,
				"likes_count":        likesCount,
				"view_count":         viewCount,
				"created_at":         createdAt.UTC().Format(time.RFC3339Nano),
				"author":             map[string]any{"name": oName, "avatar_url": oAvatar},
				"published_at":       publishedAt, "project_type": projectType,
				"owner": map[string]any{
					"id":         ownerID.String(),
					"full_name":  oName,
					"avatar_url": oAvatar,
				},
			})
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	totalPages := int((total + int64(limit) - 1) / int64(limit))
	if totalPages < 1 {
		totalPages = 1
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"items": items,
		"data":  items,
		"pagination": map[string]any{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"totalPages": totalPages,
		},
	})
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
	httputil.WriteJSON(w, http.StatusOK, items)
}

// Project reads and writes use the same fields. Each query scopes the project
// independently and joins its owner as u.
const projectDetailSQL = `jsonb_build_object(
    'id',p.id,'owner_id',p.owner_id,'title',p.title,'slug',p.slug,'tagline',p.tagline,
    'category',p.category,'tags',p.tags,'description',p.description,'cover_image_url',p.cover_image_url,
    'status',p.visibility,'visibility',p.visibility,'development_status',p.development_status,
    'like_count',p.like_count,'likes_count',p.like_count,'view_count',p.view_count,'created_at',p.created_at,
    'owner',jsonb_build_object('id',u.id,'full_name',u.full_name,'avatar_url',u.avatar_url),
    'published_at',p.published_at,'is_owner',COALESCE(p.owner_id=public.current_user_id(),false),
                'has_liked',EXISTS(SELECT 1 FROM project_likes pl WHERE pl.project_id=p.id AND pl.user_id=public.current_user_id()),
                'author',jsonb_build_object('id',u.id,'name',u.full_name,'avatar_url',u.avatar_url,
                    'slug',(SELECT sp.slug FROM student_profiles sp WHERE sp.user_id=u.id AND sp.directory_listed)),
                'contributors',ARRAY(SELECT jsonb_build_object('id',c.id,'user_id',cu.id,'name',cu.full_name,'avatar_url',cu.avatar_url,
                    'role',c.role,'status',c.status,'slug',cs.slug)
                    FROM project_contributors c JOIN users cu ON c.user_id=cu.id LEFT JOIN student_profiles cs ON cs.user_id=cu.id AND cs.directory_listed
                    WHERE c.project_id=p.id AND c.status='ACCEPTED' AND cu.deleted_at IS NULL ORDER BY c.created_at,c.id),
                'gallery_image_urls',p.gallery_image_urls,'project_type',p.project_type,'problem_statement',p.problem_statement,
				'solution',p.solution,'implementation_details',p.implementation_details,'personal_contribution',p.personal_contribution,'whats_next',p.whats_next,
				'links',ARRAY(SELECT to_jsonb(l) FROM project_links l WHERE l.project_id=p.id ORDER BY l."order"))`

func (h *Handler) listMine(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var contributing json.RawMessage
	var owned []json.RawMessage
	var publishedCount, draftsCount, unpublishedCount, totalLikes, totalViews int64
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		rows, qErr := tx.Query(ctx, `SELECT p.visibility::text,p.like_count,p.view_count,`+projectDetailSQL+`
            FROM projects p LEFT JOIN users u ON u.id=p.owner_id
            WHERE p.owner_id=$1 AND p.deleted_at IS NULL ORDER BY p.created_at DESC,p.id DESC`, uid)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		owned = make([]json.RawMessage, 0)
		for rows.Next() {
			var status string
			var likesCount, viewCount int32
			var item json.RawMessage
			if err := rows.Scan(&status, &likesCount, &viewCount, &item); err != nil {
				return err
			}
			switch status {
			case "PUBLISHED":
				publishedCount++
			case "DRAFT":
				draftsCount++
			default:
				unpublishedCount++
			}
			totalLikes += int64(likesCount)
			totalViews += int64(viewCount)
			owned = append(owned, item)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT COALESCE(jsonb_agg(jsonb_build_object(
          'id',c.id,'contributor_id',c.id,'role',c.role,'status',c.status,'created_at',c.created_at,
          'project',jsonb_build_object('id',p.id,'slug',p.slug,'title',p.title,'tagline',p.tagline,
            'visibility',p.visibility,'category',p.category,'tags',p.tags,'cover_image_url',p.cover_image_url,
            'like_count',p.like_count,'view_count',p.view_count,'owner_name',u.full_name,
            'author',jsonb_build_object('name',u.full_name,'avatar_url',u.avatar_url),
            'published_at',p.published_at,'project_type',p.project_type,'development_status',p.development_status))
          ORDER BY c.created_at DESC),'[]'::jsonb)
          FROM project_contributors c JOIN projects p ON p.id=c.project_id JOIN users u ON u.id=p.owner_id
          WHERE c.user_id=$1 AND c.status IN ('PENDING','ACCEPTED') AND p.deleted_at IS NULL`, uid).Scan(&contributing)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"owned":        owned,
		"contributing": contributing,
		"stats": map[string]any{
			"total":       len(owned),
			"published":   publishedCount,
			"drafts":      draftsCount,
			"unpublished": unpublishedCount,
			"totalLikes":  totalLikes,
			"totalViews":  totalViews,
		},
		"data": owned,
	})
}

func (h *Handler) getBySlug(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(chi.URLParam(r, "slug"))
	ctx := r.Context()
	var resp json.RawMessage
	err := database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if uid, ok := middleware.UserIDFromContext(ctx); ok {
			if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
				return sErr
			}
		}
		row := tx.QueryRow(ctx, `SELECT `+projectDetailSQL+`
            FROM projects p
			LEFT JOIN users u ON u.id = p.owner_id
			WHERE p.slug = $1 AND p.deleted_at IS NULL AND (
				p.visibility='PUBLISHED' OR p.owner_id=public.current_user_id() OR EXISTS (
					SELECT 1 FROM project_contributors pc WHERE pc.project_id=p.id AND pc.user_id=public.current_user_id() AND pc.status='ACCEPTED'
				))
			LIMIT 1
		`, slug)
		if sErr := row.Scan(&resp); sErr != nil {
			if errors.Is(sErr, pgx.ErrNoRows) {
				return httputil.NotFound("Project not found")
			}
			return sErr
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

type projectInput struct {
	Title                 *string
	Tagline               *string
	Description           *string
	Category              *string
	Tags                  []string
	Cover                 *string  `json:"coverImageUrl"`
	LegacyCover           *string  `json:"cover_image_url"`
	Gallery               []string `json:"galleryImageUrls"`
	ProjectType           *string
	DevelopmentStatus     *string
	ProblemStatement      *string
	Solution              *string
	ImplementationDetails *string
	PersonalContribution  *string
	WhatsNext             *string
	CustomSlug            string
	RightsConfirmed       bool
	PublishNow            bool
	Links                 []struct {
		Type  string `json:"type"`
		URL   string `json:"url"`
		Label string `json:"label"`
	} `json:"links"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) { h.saveProject(w, r, true) }
func (h *Handler) update(w http.ResponseWriter, r *http.Request) { h.saveProject(w, r, false) }

func (h *Handler) saveProject(w http.ResponseWriter, r *http.Request, create bool) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var pid uuid.UUID
	if !create {
		pid, err = httputil.ParseUUIDParam(r, "id")
		if err != nil {
			httputil.HandleError(w, err)
			return
		}
	}
	var p projectInput
	if err := httputil.DecodeJSON(r, &p); err != nil {
		httputil.HandleError(w, err)
		return
	}
	if p.Cover == nil {
		p.Cover = p.LegacyCover
	}
	for i, field := range []*string{p.Title, p.Tagline, p.Description} {
		if field == nil && !create {
			continue
		}
		if field == nil || strings.TrimSpace(*field) == "" || len(*field) > [3]int{200, 200, 10000}[i] {
			httputil.HandleError(w, httputil.BadRequest("invalid title, tagline or description"))
			return
		}
		*field = strings.TrimSpace(*field)
	}
	if len(p.Tags) > 20 || len(p.Gallery) > 20 || len(p.Links) > 20 || (p.PublishNow && !p.RightsConfirmed) {
		httputil.HandleError(w, httputil.BadRequest("invalid media, tags or publishing confirmation"))
		return
	}
	urls := append([]string(nil), p.Gallery...)
	if p.Cover != nil && *p.Cover != "" {
		urls = append(urls, *p.Cover)
	}
	for _, link := range p.Links {
		urls = append(urls, link.URL)
	}
	for _, u := range urls {
		if httputil.ValidateHTTPURL(u) != nil {
			httputil.HandleError(w, httputil.BadRequest("invalid project URL"))
			return
		}
	}
	slug := strings.ToLower(strings.TrimSpace(p.CustomSlug))
	if slug != "" && (len(slug) > 120 || strings.Trim(slug, "abcdefghijklmnopqrstuvwxyz0123456789-") != "") {
		httputil.HandleError(w, httputil.BadRequest("invalid project slug"))
		return
	}
	if create && slug == "" {
		slug = strings.ToLower(strings.ReplaceAll(*p.Title, " ", "-")) + "-" + uuid.New().String()[:6]
	}
	var result json.RawMessage
	ctx := r.Context()
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if create {
			if err := tx.QueryRow(ctx, `INSERT INTO projects(owner_id,title,slug,tagline,description,category,tags,cover_image_url,updated_at)
			VALUES ($1,$2,$3,$4,$5,COALESCE(NULLIF($6::text,''),'General'),COALESCE($7::text[],'{}'),COALESCE($8::text,''),now()) RETURNING id`, uid, p.Title, slug, p.Tagline, p.Description, p.Category, p.Tags, p.Cover).Scan(&pid); err != nil {
				return err
			}
		}
		tag, err := tx.Exec(ctx, `UPDATE projects SET title=COALESCE($3,title),tagline=COALESCE($4,tagline),description=COALESCE($5,description),
			category=COALESCE($6,category),tags=COALESCE($7,tags),cover_image_url=COALESCE($8,cover_image_url),
			gallery_image_urls=COALESCE($9,gallery_image_urls),project_type=COALESCE($10::"ProjectType",project_type),
			development_status=COALESCE($11::"ProjectStatus",development_status),problem_statement=COALESCE($12,problem_statement),
			solution=COALESCE($13,solution),implementation_details=COALESCE($14,implementation_details),
			personal_contribution=COALESCE($15,personal_contribution),whats_next=COALESCE($16,whats_next),
			slug=COALESCE(NULLIF($17::text,''),slug),visibility=CASE WHEN $18 AND visibility='DRAFT' THEN 'PUBLISHED' ELSE visibility END,
			published_at=CASE WHEN $18 AND visibility='DRAFT' THEN COALESCE(published_at,now()) ELSE published_at END,updated_at=now()
			WHERE id=$1 AND owner_id=$2 AND deleted_at IS NULL`, pid, uid, p.Title, p.Tagline, p.Description, p.Category, p.Tags, p.Cover, p.Gallery, p.ProjectType, p.DevelopmentStatus, p.ProblemStatement, p.Solution, p.ImplementationDetails, p.PersonalContribution, p.WhatsNext, slug, p.PublishNow)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httputil.NotFound("Project not found or forbidden")
		}
		if p.Links != nil {
			raw, err := json.Marshal(p.Links)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, "DELETE FROM project_links WHERE project_id=$1", pid); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO project_links(project_id,type,url,label,"order")
			 SELECT $1,(v->>'type')::"ProjectLinkType",v->>'url',v->>'label',n-1
			 FROM jsonb_array_elements($2::text::jsonb) WITH ORDINALITY AS l(v,n)`, pid, string(raw)); err != nil {
				return err
			}
		}
		var published, hasArtifact bool
		if err := tx.QueryRow(ctx, `SELECT visibility='PUBLISHED',EXISTS(SELECT 1 FROM project_links WHERE project_id=$1) FROM projects WHERE id=$1`, pid).Scan(&published, &hasArtifact); err != nil {
			return err
		}
		if p.PublishNow && !published {
			return httputil.Forbidden("Project cannot be published in its current state")
		}
		if published && (!p.RightsConfirmed || !hasArtifact) {
			return httputil.BadRequest("Publishing requires rights confirmation and a showcase link")
		}
		return tx.QueryRow(ctx, `SELECT `+projectDetailSQL+` FROM projects p LEFT JOIN users u ON u.id=p.owner_id WHERE p.id=$1`, pid).Scan(&result)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	code := http.StatusOK
	if create {
		code = http.StatusCreated
	}
	httputil.WriteJSON(w, code, result)
}

func (h *Handler) publish(w http.ResponseWriter, r *http.Request) {
	var body struct{ RightsConfirmed bool }
	if err := httputil.DecodeJSON(r, &body); err != nil || !body.RightsConfirmed {
		httputil.HandleError(w, httputil.BadRequest("rightsConfirmed is required"))
		return
	}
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
	var result json.RawMessage
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		if status == "PUBLISHED" {
			var hasArtifact bool
			err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM project_links WHERE project_id=$1) FROM projects WHERE id=$1 AND owner_id=$2 AND deleted_at IS NULL AND visibility IN ('DRAFT','PUBLISHED') FOR UPDATE`, pid, uid).Scan(&hasArtifact)
			if errors.Is(err, pgx.ErrNoRows) {
				return httputil.NotFound("Project not found or forbidden")
			}
			if err != nil {
				return err
			}
			if !hasArtifact {
				return httputil.BadRequest("Publishing requires a showcase link")
			}
		}
		tag, uErr := tx.Exec(ctx, `UPDATE projects SET visibility = $3::"ProjectVisibility", published_at = CASE WHEN $3 = 'PUBLISHED' THEN COALESCE(published_at, now()) ELSE published_at END, updated_at = now() WHERE id = $1 AND owner_id = $2 AND deleted_at IS NULL AND visibility IN ('DRAFT','PUBLISHED')`, pid, uid, status)
		if uErr != nil {
			return uErr
		}
		if tag.RowsAffected() == 0 {
			return httputil.NotFound("Project not found or forbidden")
		}
		return tx.QueryRow(ctx, `SELECT `+projectDetailSQL+` FROM projects p LEFT JOIN users u ON u.id=p.owner_id WHERE p.id=$1`, pid).Scan(&result)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, result)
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
	limit := httputil.ParseLimit(r, 20, 200)
	page := 1
	if raw := strings.TrimSpace(r.URL.Query().Get("page")); raw != "" {
		if n, pErr := strconv.Atoi(raw); pErr == nil && n > 0 {
			page = n
		}
	}
	offset := (page - 1) * limit
	ctx := r.Context()
	var items []map[string]any
	var total int64
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		if cErr := tx.QueryRow(ctx, `SELECT COUNT(*)::bigint FROM projects WHERE deleted_at IS NULL`).Scan(&total); cErr != nil {
			return cErr
		}
		rows, qErr := tx.Query(ctx, `
			SELECT p.id, p.owner_id, p.title, p.slug, p.tagline, p.category, p.tags,
				p.visibility::text AS status, p.like_count, p.created_at,
				COALESCE(u.email, ''), COALESCE(u.full_name, ''),
				(SELECT COUNT(*)::bigint FROM project_reports pr WHERE pr.project_id = p.id) AS reports_count
			FROM projects p
			LEFT JOIN users u ON u.id = p.owner_id
			WHERE p.deleted_at IS NULL
			ORDER BY p.created_at DESC
			LIMIT $1 OFFSET $2
		`, limit, offset)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id, ownerID uuid.UUID
			var title, slug, tagline, cat, status, ownerEmail, ownerName string
			var tags []string
			var likesCount int32
			var reportsCount int64
			var createdAt time.Time
			if sErr := rows.Scan(&id, &ownerID, &title, &slug, &tagline, &cat, &tags, &status, &likesCount, &createdAt, &ownerEmail, &ownerName, &reportsCount); sErr != nil {
				return sErr
			}
			items = append(items, map[string]any{
				"id":           id.String(),
				"owner_id":     ownerID.String(),
				"ownerEmail":   ownerEmail,
				"title":        title,
				"slug":         slug,
				"tagline":      tagline,
				"category":     cat,
				"tags":         tags,
				"status":       status,
				"visibility":   status,
				"like_count":   likesCount,
				"likes_count":  likesCount,
				"reportsCount": reportsCount,
				"created_at":   createdAt.UTC().Format(time.RFC3339Nano),
				"owner":        map[string]any{"id": ownerID.String(), "full_name": ownerName, "email": ownerEmail},
			})
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	totalPages := int((total + int64(limit) - 1) / int64(limit))
	if totalPages < 1 {
		totalPages = 1
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"items": items,
		"data":  items,
		"pagination": map[string]any{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"totalPages": totalPages,
		},
	})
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
	limit := httputil.ParseLimit(r, 20, 200)
	page := 1
	if raw := strings.TrimSpace(r.URL.Query().Get("page")); raw != "" {
		if n, pErr := strconv.Atoi(raw); pErr == nil && n > 0 {
			page = n
		}
	}
	offset := (page - 1) * limit
	statusFilter := strings.TrimSpace(r.URL.Query().Get("status"))
	ctx := r.Context()
	var items []map[string]any
	var total int64
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		where := ""
		args := []any{}
		idx := 1
		if statusFilter != "" {
			where = ` WHERE pr.status::text = $` + strconv.Itoa(idx)
			args = append(args, statusFilter)
			idx++
		}
		if cErr := tx.QueryRow(ctx, `SELECT COUNT(*)::bigint FROM project_reports pr`+where, args...).Scan(&total); cErr != nil {
			return cErr
		}
		q := `
			SELECT pr.id, pr.project_id, pr.reporter_id, pr.reason::text, pr.details, pr.status::text,
				pr.resolution_notes, pr.resolved_by_id, pr.resolved_at, pr.created_at,
				p.title, p.slug, p.visibility::text,
				COALESCE(po.full_name, ''), COALESCE(po.email, ''),
				ru.full_name, ru.email,
				res.full_name
			FROM project_reports pr
			JOIN projects p ON p.id = pr.project_id
			LEFT JOIN users po ON po.id = p.owner_id
			LEFT JOIN users ru ON ru.id = pr.reporter_id
			LEFT JOIN users res ON res.id = pr.resolved_by_id
		` + where + ` ORDER BY pr.created_at DESC LIMIT $` + strconv.Itoa(idx) + ` OFFSET $` + strconv.Itoa(idx+1)
		args = append(args, limit, offset)
		rows, qErr := tx.Query(ctx, q, args...)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id, pid uuid.UUID
			var reporterID, resolvedByID pgtype.UUID
			var reason, status, pTitle, pSlug, pVis, poName, poEmail string
			var details, resNotes, ruName, ruEmail, resName pgtype.Text
			var resolvedAt pgtype.Timestamptz
			var createdAt time.Time
			if sErr := rows.Scan(&id, &pid, &reporterID, &reason, &details, &status, &resNotes, &resolvedByID, &resolvedAt, &createdAt,
				&pTitle, &pSlug, &pVis, &poName, &poEmail, &ruName, &ruEmail, &resName,
			); sErr != nil {
				return sErr
			}
			var rID, rbID, rAt, detVal, rnVal, reporterObj, resolvedByObj any
			if reporterID.Valid {
				rID = uuid.UUID(reporterID.Bytes).String()
				reporterObj = map[string]any{"fullName": ruName.String, "email": ruEmail.String}
			}
			if resolvedByID.Valid {
				rbID = uuid.UUID(resolvedByID.Bytes).String()
				resolvedByObj = map[string]any{"fullName": resName.String}
			}
			if resolvedAt.Valid {
				rAt = resolvedAt.Time.UTC().Format(time.RFC3339Nano)
			}
			if details.Valid {
				detVal = details.String
			}
			if resNotes.Valid {
				rnVal = resNotes.String
			}
			items = append(items, map[string]any{
				"id":              id.String(),
				"projectId":       pid.String(),
				"project_id":      pid.String(),
				"reporterId":      rID,
				"reason":          reason,
				"details":         detVal,
				"status":          status,
				"resolutionNotes": rnVal,
				"resolvedById":    rbID,
				"resolvedAt":      rAt,
				"createdAt":       createdAt.UTC().Format(time.RFC3339Nano),
				"created_at":      createdAt.UTC().Format(time.RFC3339Nano),
				"project": map[string]any{
					"id":         pid.String(),
					"title":      pTitle,
					"slug":       pSlug,
					"visibility": pVis,
					"owner":      map[string]any{"fullName": poName, "email": poEmail},
				},
				"reporter":   reporterObj,
				"resolvedBy": resolvedByObj,
			})
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	totalPages := int((total + int64(limit) - 1) / int64(limit))
	if totalPages < 1 {
		totalPages = 1
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"items": items,
		"data":  items,
		"pagination": map[string]any{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"totalPages": totalPages,
		},
	})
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
		Status            string  `json:"status"`
		ResolutionNotes   *string `json:"resolution_notes"`
		ResolutionNotesCC *string `json:"resolutionNotes"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	if body.ResolutionNotes == nil && body.ResolutionNotesCC != nil {
		body.ResolutionNotes = body.ResolutionNotesCC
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

func optText(p *string) pgtype.Text {
	if p == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *p, Valid: true}
}
