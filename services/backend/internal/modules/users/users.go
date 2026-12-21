// Package users implements the Phase E /users and /v1/users endpoints.
package users

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/httputil"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

// ClubMembershipDTO represents a user's active club membership.
type ClubMembershipDTO struct {
	ClubID   string `json:"club_id"`
	ClubName string `json:"club_name"`
	Role     string `json:"role"`
}

// AcademicProfileDTO represents a user's academic batch & program assignment.
type AcademicProfileDTO struct {
	Batch struct {
		ID      string `json:"id"`
		Program struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Code string `json:"code"`
		} `json:"program"`
		AdmissionYear  int32 `json:"admission_year"`
		GraduationYear int32 `json:"graduation_year"`
	} `json:"batch"`
	AssignmentSource string `json:"assignment_source"`
}

// Handler serves /users/* and /v1/users/* endpoints.
type Handler struct {
	pool *database.AppPool
}

// NewHandler constructs a users Handler.
func NewHandler(pool *database.AppPool) *Handler {
	return &Handler{pool: pool}
}

// Routes returns the chi.Router for /users and /v1/users.
func (h *Handler) Routes(authn func(http.Handler) http.Handler) chi.Router {
	r := chi.NewRouter()
	r.Use(authn)
	r.Get("/me", h.getMe)
	r.Get("/me/profile-values", h.getProfileValues)
	r.Patch("/me", h.updateMe)
	r.Get("/{id}/profile", h.getPublicProfile)
	r.Post("/me/push-token", h.registerPushToken)
	r.Delete("/me/push-token", h.removePushToken)
	return r
}

func (h *Handler) getMe(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var resp map[string]any
	err = database.WithUserContext(ctx, h.pool, uid, func(q *sqlc.Queries) error {
		u, qErr := q.GetUserFullProfile(ctx, uid)
		if qErr != nil {
			if errors.Is(qErr, pgx.ErrNoRows) {
				return httputil.NotFound("User not found")
			}
			return qErr
		}
		memberships, mErr := q.ListUserClubMembershipsWithClub(ctx, uid)
		if mErr != nil {
			return mErr
		}
		memDTOs := make([]ClubMembershipDTO, 0, len(memberships))
		for _, m := range memberships {
			memDTOs = append(memDTOs, ClubMembershipDTO{
				ClubID:   m.ClubID.String(),
				ClubName: m.ClubName,
				Role:     m.Role,
			})
		}

		var academic *AcademicProfileDTO
		acad, aErr := q.GetUserAcademicProfileDetailed(ctx, uid)
		if aErr == nil {
			dto := &AcademicProfileDTO{AssignmentSource: acad.AssignmentSource}
			dto.Batch.ID = acad.BatchID.String()
			dto.Batch.Program.ID = acad.ProgramID.String()
			dto.Batch.Program.Name = acad.ProgramName
			dto.Batch.Program.Code = acad.ProgramCode
			dto.Batch.AdmissionYear = acad.AdmissionYear
			dto.Batch.GraduationYear = acad.GraduationYear
			academic = dto
		} else if !errors.Is(aErr, pgx.ErrNoRows) {
			return aErr
		}

		var avatar any
		if u.AvatarUrl.Valid {
			avatar = u.AvatarUrl.String
		}
		resp = map[string]any{
			"id":               u.ID.String(),
			"email":            u.Email,
			"full_name":        u.FullName,
			"avatar_url":       avatar,
			"global_role":      u.GlobalRole,
			"club_memberships": memDTOs,
			"academic_profile": academic,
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
		FullName string `json:"full_name"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	body.FullName = strings.TrimSpace(body.FullName)
	if len(body.FullName) > 120 {
		httputil.HandleError(w, httputil.BadRequest("full_name must be 120 characters or fewer"))
		return
	}

	ctx := r.Context()
	var updated sqlc.UpdateUserFullNameRow
	err = database.WithUserContext(ctx, h.pool, uid, func(q *sqlc.Queries) error {
		row, qErr := q.UpdateUserFullName(ctx, sqlc.UpdateUserFullNameParams{
			ID:      uid,
			Column2: body.FullName,
		})
		if qErr != nil {
			return qErr
		}
		updated = row
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"id":        updated.ID.String(),
		"email":     updated.Email,
		"full_name": updated.FullName,
	})
}

func (h *Handler) getPublicProfile(w http.ResponseWriter, r *http.Request) {
	callerID, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	targetID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var resp map[string]any
	err = database.WithUserContext(ctx, h.pool, callerID, func(q *sqlc.Queries) error {
		u, qErr := q.GetPublicUserBasic(ctx, targetID)
		if qErr != nil {
			if errors.Is(qErr, pgx.ErrNoRows) {
				return httputil.NotFound("User not found")
			}
			return qErr
		}
		memberships, mErr := q.ListUserClubMembershipsWithClub(ctx, targetID)
		if mErr != nil {
			return mErr
		}
		memDTOs := make([]ClubMembershipDTO, 0, len(memberships))
		for _, m := range memberships {
			memDTOs = append(memDTOs, ClubMembershipDTO{
				ClubID:   m.ClubID.String(),
				ClubName: m.ClubName,
				Role:     m.Role,
			})
		}
		var avatar any
		if u.AvatarUrl.Valid {
			avatar = u.AvatarUrl.String
		}
		resp = map[string]any{
			"id":               u.ID.String(),
			"full_name":        u.FullName,
			"avatar_url":       avatar,
			"club_memberships": memDTOs,
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) removePushToken(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		DeviceID string `json:"device_id"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	if body.DeviceID == "" || len(body.DeviceID) > 128 {
		httputil.HandleError(w, httputil.BadRequest("invalid device_id"))
		return
	}
	ctx := r.Context()
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		_, err := tx.Exec(ctx, "DELETE FROM push_tokens WHERE user_id=$1 AND device_id=$2", uid, body.DeviceID)
		return err
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) registerPushToken(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		DeviceID  string `json:"device_id"`
		ExpoToken string `json:"expo_token"`
		Platform  string `json:"platform"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	body.DeviceID = strings.TrimSpace(body.DeviceID)
	body.ExpoToken = strings.TrimSpace(body.ExpoToken)
	body.Platform = strings.TrimSpace(body.Platform)
	if body.DeviceID == "" || body.ExpoToken == "" || (body.Platform != "ios" && body.Platform != "android") {
		httputil.HandleError(w, httputil.BadRequest("device_id, expo_token, and platform (ios|android) are required"))
		return
	}
	if len(body.DeviceID) > 128 || !isValidExpoPushToken(body.ExpoToken) {
		httputil.HandleError(w, httputil.BadRequest("invalid device_id or expo_token format"))
		return
	}

	ctx := r.Context()
	var row sqlc.UpsertPushTokenRow
	err = database.WithUserContext(ctx, h.pool, uid, func(q *sqlc.Queries) error {
		existing, lErr := q.ListUserPushTokens(ctx, uid)
		if lErr != nil {
			return lErr
		}
		alreadyRegistered := false
		for _, tok := range existing {
			if tok == body.ExpoToken {
				alreadyRegistered = true
				break
			}
		}
		if !alreadyRegistered && len(existing) >= 10 {
			return httputil.BadRequest("maximum number of push tokens per user reached")
		}
		rRow, qErr := q.UpsertPushToken(ctx, sqlc.UpsertPushTokenParams{
			UserID:    uid,
			DeviceID:  body.DeviceID,
			ExpoToken: body.ExpoToken,
			Platform:  body.Platform,
		})
		if qErr != nil {
			return qErr
		}
		row = rRow
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"device_id":  row.DeviceID,
		"expo_token": row.ExpoToken,
		"platform":   row.Platform,
	})
}

func (h *Handler) getProfileValues(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var items []map[string]any
	err = database.WithUserContext(ctx, h.pool, uid, func(q *sqlc.Queries) error {
		rows, qErr := q.ListUserProfileValues(ctx, uid)
		if qErr != nil {
			return qErr
		}
		items = make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			var opts any
			if row.FieldOptions != "" {
				_ = json.Unmarshal([]byte(row.FieldOptions), &opts)
			}
			items = append(items, map[string]any{
				"id":                  row.ID.String(),
				"user_id":             row.UserID.String(),
				"field_definition_id": row.FieldDefinitionID.String(),
				"value":               row.Value,
				"updated_at":          row.UpdatedAt.UTC().Format(time.RFC3339Nano),
				"fieldDefinition": map[string]any{
					"id":         row.FieldDefinitionID.String(),
					"key":        row.FieldKey,
					"label":      row.FieldLabel,
					"fieldType":  row.FieldType,
					"options":    opts,
					"isReusable": row.FieldIsReusable,
				},
			})
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": items})
}

func isValidExpoPushToken(token string) bool {
	if len(token) > 255 || len(token) < 16 {
		return false
	}
	var inner string
	switch {
	case strings.HasPrefix(token, "ExponentPushToken[") && strings.HasSuffix(token, "]"):
		inner = strings.TrimSuffix(strings.TrimPrefix(token, "ExponentPushToken["), "]")
	case strings.HasPrefix(token, "ExpoPushToken[") && strings.HasSuffix(token, "]"):
		inner = strings.TrimSuffix(strings.TrimPrefix(token, "ExpoPushToken["), "]")
	default:
		return false
	}
	if len(inner) < 1 || len(inner) > 200 {
		return false
	}
	for _, r := range inner {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == ':' {
			continue
		}
		return false
	}
	return true
}

// Keep unused import guard clean
var _ = middleware.UserIDFromContext
var _ = context.Background
var _ = uuid.Nil
