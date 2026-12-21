// Package policies implements /v1/policies/:slug and /v1/admin/policies/:slug.
package policies

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/httputil"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

// Handler serves public and admin policy endpoints.
type Handler struct {
	pool *database.AppPool
}

// NewHandler constructs a policies Handler.
func NewHandler(pool *database.AppPool) *Handler {
	return &Handler{pool: pool}
}

// PublicRoutes returns /v1/policies routes.
func (h *Handler) PublicRoutes() chi.Router {
	r := chi.NewRouter()
	r.Get("/{slug}", h.getPublished)
	return r
}

// AdminRoutes returns /v1/admin/policies routes (PLATFORM_ADMIN only).
func (h *Handler) AdminRoutes(authn func(http.Handler) http.Handler, authz *middleware.Authorizer) chi.Router {
	r := chi.NewRouter()
	r.Use(authn, authz.RequireRole("PLATFORM_ADMIN"))
	r.Get("/{slug}", h.getAdmin)
	r.Put("/{slug}", h.updateAdmin)
	return r
}

func (h *Handler) getPublished(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(chi.URLParam(r, "slug"))
	if slug == "" || len(slug) > 64 {
		httputil.HandleError(w, httputil.BadRequest("Invalid policy slug"))
		return
	}
	ctx := r.Context()
	var policy sqlc.GetPublishedPolicyBySlugRow
	err := database.WithSystemTx(ctx, h.pool, func(_ pgx.Tx, q *sqlc.Queries) error {
		row, qErr := q.GetPublishedPolicyBySlug(ctx, slug)
		if qErr != nil {
			if errors.Is(qErr, pgx.ErrNoRows) {
				return httputil.NotFound("Policy with slug '" + slug + "' was not found")
			}
			return qErr
		}
		policy = row
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}

	var publishedAt any
	if policy.PublishedAt.Valid {
		iso := policy.PublishedAt.Time.UTC().Format(time.RFC3339Nano)
		publishedAt = iso
		w.Header().Set("x-nst-origin-timestamp", iso)
	}
	w.Header().Set("Cache-Control", "public, max-age=60, s-maxage=60, stale-while-revalidate=60")
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"slug":              policy.Slug,
		"title":             policy.Title,
		"content":           policy.PublishedContent,
		"published_version": policy.PublishedVersion,
		"published_at":      publishedAt,
	})
}

func (h *Handler) getAdmin(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	slug := strings.TrimSpace(chi.URLParam(r, "slug"))
	ctx := r.Context()
	var resp map[string]any
	err = database.WithUserContext(ctx, h.pool, uid, func(q *sqlc.Queries) error {
		p, qErr := q.GetAdminPolicyBySlug(ctx, slug)
		if qErr != nil {
			if errors.Is(qErr, pgx.ErrNoRows) {
				return httputil.NotFound("Policy with slug '" + slug + "' was not found")
			}
			return qErr
		}
		var publishedAt any
		if p.PublishedAt.Valid {
			publishedAt = p.PublishedAt.Time.UTC().Format(time.RFC3339Nano)
		}
		var publishedBy any
		if p.PublishedByID.Valid {
			publishedBy = map[string]any{
				"id":        uuidString(p.PublishedByID),
				"full_name": p.PublishedByName.String,
				"email":     p.PublishedByEmail.String,
			}
		}
		resp = map[string]any{
			"slug":                 p.Slug,
			"title":                p.Title,
			"published_content":    p.PublishedContent,
			"draft_content":        p.DraftContent,
			"concurrency_revision": p.ConcurrencyRevision,
			"published_version":    p.PublishedVersion,
			"published_at":         publishedAt,
			"updated_at":           p.UpdatedAt.UTC().Format(time.RFC3339Nano),
			"published_by":         publishedBy,
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) updateAdmin(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	slug := strings.TrimSpace(chi.URLParam(r, "slug"))
	var body struct {
		Action                  string `json:"action"`
		Content                 string `json:"content"`
		Title                   string `json:"title"`
		BaseConcurrencyRevision int32  `json:"base_concurrency_revision"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	if body.Action != "SAVE_DRAFT" && body.Action != "PUBLISH" {
		httputil.HandleError(w, httputil.BadRequest("action must be SAVE_DRAFT or PUBLISH"))
		return
	}

	ctx := r.Context()
	now := time.Now().UTC()
	var conflictPayload map[string]any
	var resp map[string]any

	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, q *sqlc.Queries) error {
		// Serialize revision checks and writes for this policy, including publish vs save.
		if _, err := tx.Exec(ctx, "SELECT slug FROM system_policies WHERE slug=$1 FOR UPDATE", slug); err != nil {
			return err
		}
		p, qErr := q.GetAdminPolicyBySlug(ctx, slug)
		if qErr != nil {
			if errors.Is(qErr, pgx.ErrNoRows) {
				return httputil.NotFound("Policy with slug '" + slug + "' was not found")
			}
			return qErr
		}

		if p.ConcurrencyRevision != body.BaseConcurrencyRevision {
			var lastMod any
			if p.PublishedByID.Valid {
				lastMod = map[string]any{"name": p.PublishedByName.String, "email": p.PublishedByEmail.String}
			}
			if actor, aErr := q.GetLastPolicyAuditActor(ctx); aErr == nil {
				lastMod = map[string]any{"name": actor.FullName, "email": actor.Email}
			}
			conflictPayload = map[string]any{
				"error":                        "CONCURRENT_POLICY_MODIFICATION",
				"message":                      "Policy was modified by another administrator. Your local edits have been preserved.",
				"current_concurrency_revision": p.ConcurrencyRevision,
				"current_published_version":    p.PublishedVersion,
				"server_draft_content":         p.DraftContent,
				"last_modified_by":             lastMod,
			}
			return nil
		}

		nextRev := p.ConcurrencyRevision + 1
		if body.Action == "SAVE_DRAFT" {
			updated, uErr := q.SavePolicyDraft(ctx, sqlc.SavePolicyDraftParams{
				Slug:                slug,
				DraftContent:        body.Content,
				Column3:             strings.TrimSpace(body.Title),
				ConcurrencyRevision: nextRev,
				UpdatedAt:           now,
			})
			if uErr != nil {
				return uErr
			}
			sum := sha256.Sum256([]byte(body.Content))
			_ = sum
			if lErr := q.InsertAuditLog(ctx, sqlc.InsertAuditLogParams{
				ActorID:    pgtype.UUID{Bytes: uid, Valid: true},
				Action:     "POLICY_SAVED_DRAFT",
				EntityType: "SystemPolicy",
				Column6:    `{"slug":"` + slug + `","draft_content_sha256":"` + hex.EncodeToString(sum[:]) + `"}`,
			}); lErr != nil {
				return lErr
			}
			resp = map[string]any{
				"status":               "SUCCESS",
				"slug":                 slug,
				"action":               "SAVE_DRAFT",
				"concurrency_revision": updated.ConcurrencyRevision,
				"published_version":    updated.PublishedVersion,
				"updated_at":           updated.UpdatedAt.UTC().Format(time.RFC3339Nano),
			}
			return nil
		}

		nextPubVer := p.PublishedVersion + 1
		if pErr := q.PublishPolicy(ctx, sqlc.PublishPolicyParams{
			Slug:                slug,
			PublishedContent:    body.Content,
			Column3:             strings.TrimSpace(body.Title),
			ConcurrencyRevision: nextRev,
			PublishedVersion:    nextPubVer,
			PublishedAt:         pgtype.Timestamptz{Time: now, Valid: true},
			PublishedByID:       pgtype.UUID{Bytes: uid, Valid: true},
		}); pErr != nil {
			return pErr
		}
		if lErr := q.InsertAuditLog(ctx, sqlc.InsertAuditLogParams{
			ActorID:    pgtype.UUID{Bytes: uid, Valid: true},
			Action:     "POLICY_PUBLISHED",
			EntityType: "SystemPolicy",
			Column6:    `{"slug":"` + slug + `"}`,
		}); lErr != nil {
			return lErr
		}
		resp = map[string]any{
			"status":               "SUCCESS",
			"slug":                 slug,
			"action":               "PUBLISH",
			"concurrency_revision": nextRev,
			"published_version":    nextPubVer,
			"published_at":         now.Format(time.RFC3339Nano),
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	if conflictPayload != nil {
		httputil.WriteJSON(w, http.StatusConflict, conflictPayload)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func uuidString(u pgtype.UUID) string {
	b := u.Bytes
	return hex.EncodeToString(b[0:4]) + "-" + hex.EncodeToString(b[4:6]) + "-" + hex.EncodeToString(b[6:8]) + "-" + hex.EncodeToString(b[8:10]) + "-" + hex.EncodeToString(b[10:16])
}
