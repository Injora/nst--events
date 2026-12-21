// Package eventresults implements /v1/events/*/results/* and /v1/events/users/*/achievements.
package eventresults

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
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

// Handler serves event results endpoints.
type Handler struct {
	pool *database.AppPool
}

// NewHandler constructs an eventresults Handler.
func NewHandler(pool *database.AppPool) *Handler {
	return &Handler{pool: pool}
}

// Mount registers event-results routes on r (mounted at /v1/events).
func (h *Handler) Mount(
	r chi.Router,
	authn func(http.Handler) http.Handler,
	optAuthn func(http.Handler) http.Handler,
	authz *middleware.Authorizer,
) {
	eventIDParam := func(r *http.Request) (uuid.UUID, error) { return httputil.ParseUUIDParam(r, "id") }

	r.With(optAuthn).Get("/public/{slug}/results", h.getPublicResults)
	r.With(authn).Post("/{id}/results/report", h.reportResult)
	r.With(optAuthn).Get("/users/{id}/achievements", h.getUserAchievements)

	r.With(authn, authz.CanManageEvent(eventIDParam)).Get("/{id}/results/manage", h.getManage)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Get("/{id}/results/eligible-participants", h.eligibleParticipants)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Get("/{id}/results/eligible-teams", h.eligibleTeams)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Post("/{id}/results/draft", h.saveDraft)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Post("/{id}/results/publish", h.publish)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Post("/{id}/results/correction", h.correction)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Post("/{id}/results/withdraw", h.withdraw)
	r.With(authn, authz.CanManageEvent(eventIDParam)).Post("/{id}/results/restore", h.restore)
}

func (h *Handler) getPublicResults(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(chi.URLParam(r, "slug"))
	ctx := r.Context()
	var resp json.RawMessage
	err := database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if uid, ok := middleware.UserIDFromContext(ctx); ok {
			if _, err := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); err != nil {
				return err
			}
		}
		err := tx.QueryRow(ctx, `SELECT jsonb_build_object(
        'event_id',e.id,'title',e.title,'event',jsonb_build_object('id',e.id,'title',e.title,'slug',e.slug,
        'visibility',e.visibility,'start_time',e.start_time,'end_time',e.end_time,'event_type',e.event_type,'registration_type',e.registration_type,
        'primary_club',(SELECT jsonb_build_object('id',c.id,'name',c.name) FROM event_clubs ec JOIN clubs c ON c.id=ec.club_id WHERE ec.event_id=e.id AND ec.is_primary LIMIT 1)),
        'status',COALESCE(s.status::text,'NOT_CONFIGURED'),'entries',COALESCE(aw.all_awards,'[]'),
        'results',CASE WHEN r.id IS NOT NULL THEN jsonb_build_object('revision_number',r.revision_number,
          'published_at',r.published_at,'correction_reason',r.correction_reason,'is_correction',r.revision_number>1,
          'podium',COALESCE(aw.podium,'[]'),'additional_ranked',COALESCE(aw.other,'[]'),
          'special_awards',COALESCE(aw.special,'[]'),'all_awards',COALESCE(aw.all_awards,'[]')) END)
        FROM events e LEFT JOIN event_result_sets s ON s.event_id=e.id
        LEFT JOIN event_result_revisions r ON r.id=s.active_published_revision_id AND r.result_set_id=s.id
          AND s.status='PUBLISHED' AND r.status='PUBLISHED'
        LEFT JOIN LATERAL (
          SELECT jsonb_agg(doc ORDER BY display_order,id) all_awards,
           jsonb_agg(doc ORDER BY placement,display_order,id) FILTER(WHERE award_type='RANKED_PLACEMENT' AND placement<=3) podium,
           jsonb_agg(doc ORDER BY placement,display_order,id) FILTER(WHERE award_type='RANKED_PLACEMENT' AND placement>3) other,
           jsonb_agg(doc ORDER BY display_order,id) FILTER(WHERE award_type<>'RANKED_PLACEMENT') special
          FROM (SELECT a.*,jsonb_build_object('id',a.id,'award_type',a.award_type,'title',a.title,'description',a.description,
            'placement',a.placement,'is_tied',a.is_tied,'tie_ranking_type',a.tie_ranking_type,'display_order',a.display_order,
            'project_links',ARRAY(SELECT jsonb_build_object('id',l.id,'type',CASE WHEN l.project_id IS NULL THEN 'EXTERNAL_URL' ELSE 'NST_PROJECT' END,
              'project_id',pr.id,'project',CASE WHEN pr.id IS NOT NULL THEN jsonb_build_object('id',pr.id,'title',pr.title,'slug',pr.slug) END,
              'external_url',l.external_project_url,'title_snapshot',l.project_title_snapshot) FROM award_project_links l
              LEFT JOIN projects pr ON pr.id=l.project_id AND pr.visibility='PUBLISHED' AND pr.deleted_at IS NULL
              WHERE l.award_id=a.id AND (pr.id IS NOT NULL OR l.external_project_url IS NOT NULL)),
            'recipients',ARRAY(SELECT jsonb_build_object('id',p.id,'recipient_type',p.recipient_type,
              'student',CASE WHEN u.id IS NOT NULL THEN jsonb_build_object('id',u.id,'name',u.full_name,'avatar_url',u.avatar_url) END,
              'team',CASE WHEN t.id IS NOT NULL THEN jsonb_build_object('id',t.id,'name',t.name) END,
              'external',CASE WHEN p.external_name IS NOT NULL THEN jsonb_build_object('name',p.external_name,'details',p.external_details) END,
              'members',ARRAY(SELECT jsonb_build_object('id',m.id,'name',m.display_name_snapshot,'avatar_url',m.avatar_url_snapshot,'team_role',m.team_role_snapshot)
                FROM award_recipient_members m WHERE m.recipient_id=p.id ORDER BY m.id))
              FROM award_recipients p LEFT JOIN users u ON u.id=p.user_id AND u.deleted_at IS NULL LEFT JOIN teams t ON t.id=p.team_id
              WHERE p.award_id=a.id ORDER BY p.id)) doc FROM event_awards a WHERE a.revision_id=r.id) awards
        ) aw ON true WHERE e.slug=$1 AND e.deleted_at IS NULL AND e.visibility='PUBLIC' AND e.state IN ('PUBLISHED','ARCHIVED')`, slug).Scan(&resp)
		if errors.Is(err, pgx.ErrNoRows) {
			return httputil.NotFound("Event not found")
		}
		return err
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) reportResult(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Reason  string `json:"reason"`
		Details string `json:"details"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	reason := strings.TrimSpace(body.Reason)
	details := strings.TrimSpace(body.Details)
	if reason == "" || details == "" {
		httputil.HandleError(w, httputil.BadRequest("reason and details are required"))
		return
	}
	if len(reason) > 100 || len(details) > 2000 {
		httputil.HandleError(w, httputil.BadRequest("reason (max 100 chars) or details (max 2000 chars) exceeds maximum length"))
		return
	}
	ctx := r.Context()
	var reportID uuid.UUID
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var rsID, revID pgtype.UUID
		if qErr := tx.QueryRow(ctx, `SELECT id, active_published_revision_id FROM event_result_sets WHERE event_id = $1 LIMIT 1`, eid).Scan(&rsID, &revID); qErr != nil || !revID.Valid {
			return httputil.NotFound("Published results not found for event")
		}
		var dupExists bool
		if dErr := tx.QueryRow(ctx, `
			SELECT EXISTS(
				SELECT 1 FROM result_reports
				WHERE result_set_id = $1 AND revision_id = $2 AND reporter_id = $3
			)
		`, rsID, revID, uid).Scan(&dupExists); dErr != nil {
			return dErr
		}
		if dupExists {
			return httputil.Conflict("DUPLICATE_REPORT", "You have already reported this result")
		}
		return tx.QueryRow(ctx, `
			INSERT INTO result_reports (result_set_id, revision_id, reporter_id, reason, details)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id
		`, rsID, revID, uid, reason, details).Scan(&reportID)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"id": reportID.String(), "status": "PENDING"})
}

func (h *Handler) getUserAchievements(w http.ResponseWriter, r *http.Request) {
	targetUID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var items []map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if uid, ok := middleware.UserIDFromContext(ctx); ok {
			_, _ = tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String())
		}
		rows, qErr := tx.Query(ctx, `
			SELECT er.id, er.event_id, er.result_type::text, er.created_at, e.title, e.slug
			FROM event_results er
			JOIN events e ON e.id = er.event_id
			WHERE er.user_id = $1 AND e.deleted_at IS NULL
			ORDER BY er.created_at DESC
		`, targetUID)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id, eid uuid.UUID
			var rType, title string
			var slug pgtype.Text
			var createdAt time.Time
			if sErr := rows.Scan(&id, &eid, &rType, &createdAt, &title, &slug); sErr != nil {
				return sErr
			}
			var s any
			if slug.Valid {
				s = slug.String
			}
			items = append(items, map[string]any{
				"id": id.String(), "event_id": eid.String(), "result_type": rType,
				"event_title": title, "event_slug": s, "created_at": createdAt.UTC().Format(time.RFC3339Nano),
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

// Only hydrate the two revisions the editor displays.
const organizerWorkspaceSQL = `
SELECT jsonb_build_object('id',e.id,'slug',e.slug,'title',e.title,'visibility',e.visibility,
 'registration_type',e.registration_type,'state',e.state,'primary_club',(
 SELECT jsonb_build_object('id',c.id,'name',c.name) FROM clubs c JOIN event_clubs ec ON c.id=ec.club_id
 WHERE ec.event_id=e.id AND ec.is_primary LIMIT 1)),
 s.id, COALESCE(s.status::text,'NOT_CONFIGURED'), revisions.docs->s.current_draft_revision_id::text,
 revisions.docs->s.active_published_revision_id::text, revisions.history
FROM events e LEFT JOIN event_result_sets s ON s.event_id=e.id
LEFT JOIN LATERAL (
 SELECT COALESCE(jsonb_agg(jsonb_build_object('id',r.id,'revisionNumber',r.revision_number,'status',r.status)
 ORDER BY r.revision_number DESC),'[]') history,
 jsonb_object_agg(r.id,jsonb_build_object('id',r.id,'revisionNumber',r.revision_number,'version',r.version,
 'awards',ARRAY(SELECT jsonb_build_object('id',a.id,'title',a.title,'awardType',a.award_type,'placement',a.placement,
 'description',a.description,'displayOrder',a.display_order,'isTied',a.is_tied,'tieRankingType',a.tie_ranking_type,
 'projectLinks',ARRAY(SELECT jsonb_build_object('projectId',l.project_id,'externalProjectUrl',l.external_project_url,
 'projectTitleSnapshot',l.project_title_snapshot) FROM award_project_links l WHERE l.award_id=a.id),
 'recipients',ARRAY(SELECT jsonb_build_object('id',p.id,'recipientType',p.recipient_type,'userId',p.user_id,
 'registrationId',p.registration_id,'teamId',p.team_id,'externalName',p.external_name,'externalDetails',p.external_details,
 'user',CASE WHEN u.id IS NOT NULL THEN jsonb_build_object('id',u.id,'fullName',u.full_name,'avatarUrl',u.avatar_url) END,
 'team',CASE WHEN t.id IS NOT NULL THEN jsonb_build_object('id',t.id,'name',t.name) END,
 'members',ARRAY(SELECT jsonb_build_object('id',m.id,'userId',m.user_id,'registrationId',m.registration_id,
 'displayNameSnapshot',m.display_name_snapshot,'avatarUrlSnapshot',m.avatar_url_snapshot,
 'teamRoleSnapshot',m.team_role_snapshot,'rollNumberSnapshot',m.roll_number_snapshot,'isAuthorizedException',m.is_authorized_exception)
 FROM award_recipient_members m WHERE m.recipient_id=p.id))
 FROM award_recipients p LEFT JOIN users u ON u.id=p.user_id LEFT JOIN teams t ON t.id=p.team_id WHERE p.award_id=a.id))
 FROM event_awards a WHERE a.revision_id=r.id ORDER BY a.display_order)))
 FILTER (WHERE r.id IN (s.current_draft_revision_id,s.active_published_revision_id)) docs
 FROM event_result_revisions r WHERE r.result_set_id=s.id
) revisions ON true
WHERE e.id=$1 AND e.deleted_at IS NULL`

func (h *Handler) getManage(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eid, err := httputil.ParseUUIDParam(r, "id")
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
		var event, draft, published, history json.RawMessage
		var setID pgtype.UUID
		var status string
		err := tx.QueryRow(ctx, organizerWorkspaceSQL, eid).Scan(&event, &setID, &status, &draft, &published, &history)
		if errors.Is(err, pgx.ErrNoRows) {
			return httputil.NotFound("Event not found")
		}
		if err != nil {
			return err
		}
		resp = map[string]any{
			"event_id": eid.String(), "id": setID, "status": status, "event": event,
			"result_set": map[string]any{"id": setID, "status": status},
			"draft":      draft, "active_published": published, "revision_history": history, "revisions": history,
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) eligibleParticipants(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eid, err := httputil.ParseUUIDParam(r, "id")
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
			SELECT er.id, u.id, u.full_name, u.email
			FROM event_registrations er
			JOIN users u ON u.id = er.user_id
			WHERE er.event_id = $1 AND er.deleted_at IS NULL AND er.registration_status = 'REGISTERED'
			  AND ($2::text = '' OR u.full_name ILIKE '%' || $2 || '%')
			ORDER BY u.full_name ASC
		`, eid, strings.TrimSpace(r.URL.Query().Get("search")))
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var rid, id uuid.UUID
			var name, email string
			if sErr := rows.Scan(&rid, &id, &name, &email); sErr != nil {
				return sErr
			}
			items = append(items, map[string]any{"id": id.String(), "registration_id": rid.String(), "user_id": id.String(), "full_name": name, "email": email})
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) eligibleTeams(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eid, err := httputil.ParseUUIDParam(r, "id")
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
			SELECT t.id,t.name,t.leader_id,t.status::text,
				COALESCE(jsonb_agg(jsonb_build_object('registration_id',er.id,'user_id',u.id,'full_name',u.full_name,
					'team_role',CASE WHEN u.id=t.leader_id THEN 'LEADER' ELSE 'MEMBER' END) ORDER BY u.full_name)
					FILTER (WHERE u.id IS NOT NULL),'[]')
			FROM teams t
			LEFT JOIN event_registrations er ON er.team_id=t.id AND er.event_id=t.event_id AND er.deleted_at IS NULL AND er.registration_status='REGISTERED'
			LEFT JOIN users u ON u.id=er.user_id
			WHERE t.event_id=$1 AND t.deleted_at IS NULL AND t.status IN ('FORMING','REGISTERED')
				AND ($2::text='' OR t.name ILIKE '%' || $2 || '%')
			GROUP BY t.id ORDER BY t.name
		`, eid, strings.TrimSpace(r.URL.Query().Get("search")))
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id, leaderID uuid.UUID
			var name, status string
			var members json.RawMessage
			if sErr := rows.Scan(&id, &name, &leaderID, &status, &members); sErr != nil {
				return sErr
			}
			items = append(items, map[string]any{"id": id.String(), "team_id": id.String(), "name": name, "leader_id": leaderID.String(), "status": status, "members": members})
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) saveDraft(w http.ResponseWriter, r *http.Request) {
	h.upsertResultSetLifecycle(w, r, "DRAFT")
}

func (h *Handler) publish(w http.ResponseWriter, r *http.Request) {
	h.upsertResultSetLifecycle(w, r, "PUBLISHED")
}

func (h *Handler) correction(w http.ResponseWriter, r *http.Request) {
	h.upsertResultSetLifecycle(w, r, "PUBLISHED")
}

func (h *Handler) withdraw(w http.ResponseWriter, r *http.Request) {
	h.upsertResultSetLifecycle(w, r, "WITHDRAWN")
}

func (h *Handler) restore(w http.ResponseWriter, r *http.Request) {
	h.upsertResultSetLifecycle(w, r, "PUBLISHED")
}

func (h *Handler) upsertResultSetLifecycle(w http.ResponseWriter, r *http.Request, targetStatus string) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var rsID uuid.UUID
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		return tx.QueryRow(ctx, `
			INSERT INTO event_result_sets (event_id, status, updated_at)
			VALUES ($1, $2::"ResultLifecycleState", now())
			ON CONFLICT (event_id) DO UPDATE SET status = EXCLUDED.status, updated_at = now()
			RETURNING id
		`, eid, targetStatus).Scan(&rsID)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"id": rsID.String(), "event_id": eid.String(), "status": targetStatus})
}
