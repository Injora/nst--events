// Package fielddefs implements /v1/field-definitions.
package fielddefs

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/httputil"
)

// Handler serves /v1/field-definitions.
type Handler struct {
	pool *database.AppPool
}

// NewHandler constructs a fielddefs Handler.
func NewHandler(pool *database.AppPool) *Handler {
	return &Handler{pool: pool}
}

// Routes returns /v1/field-definitions routes.
func (h *Handler) Routes(authn func(http.Handler) http.Handler) chi.Router {
	r := chi.NewRouter()
	r.Use(authn)
	r.Get("/", h.list)
	r.Post("/", h.create)
	return r
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var items []map[string]any
	err = database.WithUserContext(ctx, h.pool, uid, func(q *sqlc.Queries) error {
		rows, qErr := q.ListFieldDefinitions(ctx)
		if qErr != nil {
			return qErr
		}
		items = make([]map[string]any, 0, len(rows))
		for _, fd := range rows {
			items = append(items, mapFieldDef(fd.ID.String(), fd.Key, fd.Label, fd.FieldType, fd.Options, fd.IsReusable, fd.CreatedByClubID, fd.CreatedAt))
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Key        string `json:"key"`
		Label      string `json:"label"`
		FieldType  string `json:"fieldType"`
		Options    any    `json:"options"`
		IsReusable *bool  `json:"isReusable"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	body.Key = strings.TrimSpace(body.Key)
	body.Label = strings.TrimSpace(body.Label)
	if body.Key == "" || body.Label == "" || body.FieldType == "" {
		httputil.HandleError(w, httputil.BadRequest("key, label, and fieldType are required"))
		return
	}
	isReusable := true
	if body.IsReusable != nil {
		isReusable = *body.IsReusable
	}
	optsJSON := ""
	if body.Options != nil {
		raw, mErr := json.Marshal(body.Options)
		if mErr != nil {
			httputil.HandleError(w, httputil.BadRequest("invalid options JSON"))
			return
		}
		optsJSON = string(raw)
	}

	ctx := r.Context()
	var resp map[string]any
	err = database.WithUserContext(ctx, h.pool, uid, func(q *sqlc.Queries) error {
		user, uErr := q.GetUserByID(ctx, uid)
		if uErr != nil {
			return httputil.Forbidden("User not found")
		}
		var derivedClubID pgtype.UUID
		if !slices.Contains([]string{"PLATFORM_ADMIN", "FACULTY_ADMIN"}, string(user.GlobalRole)) {
			clubID, mErr := q.GetAnyOrganizerClubMembership(ctx, sqlc.GetAnyOrganizerClubMembershipParams{
				UserID:  uid,
				Column2: []string{"CLUB_ADMIN", "CORE_MEMBER"},
			})
			if mErr != nil {
				if errors.Is(mErr, pgx.ErrNoRows) {
					return httputil.Forbidden("Insufficient permissions to create field definitions")
				}
				return mErr
			}
			derivedClubID = pgtype.UUID{Bytes: clubID, Valid: true}
		}

		created, cErr := q.CreateFieldDefinition(ctx, sqlc.CreateFieldDefinitionParams{
			Key:             body.Key,
			Label:           body.Label,
			Column3:         sqlc.FieldType(body.FieldType),
			Column4:         optsJSON,
			IsReusable:      isReusable,
			CreatedByClubID: derivedClubID,
		})
		if cErr != nil {
			return cErr
		}
		resp = mapFieldDef(created.ID.String(), created.Key, created.Label, created.FieldType, created.Options, created.IsReusable, created.CreatedByClubID, created.CreatedAt)
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"data": resp})
}

func mapFieldDef(id, key, label, fieldType, optsRaw string, isReusable bool, clubID pgtype.UUID, createdAt time.Time) map[string]any {
	var opts any
	if optsRaw != "" {
		_ = json.Unmarshal([]byte(optsRaw), &opts)
	}
	var club any
	if clubID.Valid {
		club = clubID.String()
	}
	return map[string]any{
		"id":              id,
		"key":             key,
		"label":           label,
		"fieldType":       fieldType,
		"options":         opts,
		"isReusable":      isReusable,
		"createdByClubId": club,
		"createdAt":       createdAt.UTC().Format(time.RFC3339Nano),
	}
}
