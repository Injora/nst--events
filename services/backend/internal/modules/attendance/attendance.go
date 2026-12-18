package attendance

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/httputil"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/notifications"
)

const attendancePointsAwarded = 5

// Handler serves Phase F attendance endpoints under /v1.
type Handler struct {
	pool              *database.AppPool
	logger            *slog.Logger
	totpWindowSeconds int
	clock             func() time.Time
}

// NewHandler constructs an attendance Handler with the configured TOTP rotation window.
func NewHandler(pool *database.AppPool, logger *slog.Logger, totpWindowSeconds int) *Handler {
	if totpWindowSeconds <= 0 {
		totpWindowSeconds = DefaultTOTPWindowSeconds
	}
	return &Handler{
		pool:              pool,
		logger:            logger,
		totpWindowSeconds: totpWindowSeconds,
		clock:             time.Now,
	}
}

// MountAttendanceRoutes registers /v1/attendance/* routes.
func (h *Handler) MountAttendanceRoutes(r chi.Router, authn func(http.Handler) http.Handler, authz *middleware.Authorizer) {
	sessionEventFromBody := func(req *http.Request) (uuid.UUID, error) {
		uid, uErr := httputil.RequireUserID(req)
		if uErr != nil {
			return uuid.Nil, uErr
		}
		rawBody, rErr := io.ReadAll(io.LimitReader(req.Body, 1<<20))
		if rErr != nil {
			return uuid.Nil, httputil.BadRequest("Invalid request body")
		}
		_ = req.Body.Close()
		req.Body = io.NopCloser(bytes.NewReader(rawBody))

		var body struct {
			SessionID string `json:"session_id"`
		}
		if dErr := json.Unmarshal(rawBody, &body); dErr != nil {
			return uuid.Nil, httputil.BadRequest("Invalid JSON body")
		}
		sid, pErr := uuid.Parse(body.SessionID)
		if pErr != nil {
			return uuid.Nil, httputil.BadRequest("Invalid session ID")
		}
		ctx := req.Context()
		var eventID uuid.UUID
		err := database.WithUserContextTx(ctx, h.pool, uid, func(_ pgx.Tx, q *sqlc.Queries) error {
			id, qErr := q.GetSessionEventID(ctx, sid)
			if qErr != nil {
				return qErr
			}
			eventID = id
			return nil
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, httputil.NotFound("Session not found")
		}
		if err != nil {
			return uuid.Nil, err
		}
		return eventID, nil
	}

	r.With(authn, authz.CanManageEvent(sessionEventFromBody)).Post("/generate-qr", h.generateQR)
	r.With(authn).Post("/mark", h.markAttendance)
	r.With(authn).Post("/sync-offline", h.syncOfflineDisabled)
	r.With(authn).Post("/disputes", h.submitDispute)
	r.With(authn).Get("/disputes", h.getDisputes)
	r.With(authn).Patch("/disputes/{id}", h.resolveDispute)
	r.With(authn).Patch("/{id}/review", h.reviewFlagged)
}

// MountEventRoutes registers /v1/events/{id}/attendance* routes.
func (h *Handler) MountEventRoutes(r chi.Router, authn func(http.Handler) http.Handler, authz *middleware.Authorizer) {
	eventIDParam := func(req *http.Request) (uuid.UUID, error) {
		return httputil.ParseUUIDParam(req, "id")
	}

	r.With(authn, authz.CanManageEvent(eventIDParam, "CLUB_ADMIN", "CORE_MEMBER", "FACULTY_MENTOR")).Get("/{id}/attendance/roster", h.getAttendanceRoster)
	r.With(authn, authz.CanManageEvent(eventIDParam, "CLUB_ADMIN", "CORE_MEMBER", "FACULTY_MENTOR")).Get("/{id}/attendance", h.getEventAttendance)
	r.With(authn, authz.CanManageEvent(eventIDParam, "CLUB_ADMIN", "CORE_MEMBER", "FACULTY_MENTOR")).Get("/{id}/attendance/export", h.exportEventAttendance)
	r.With(authn, authz.CanManageEvent(eventIDParam, "CLUB_ADMIN")).Post("/{id}/attendance/manual", h.manualMarkAttendance)
	r.With(authn, authz.CanManageEvent(eventIDParam, "CLUB_ADMIN")).Post("/{id}/attendance/manual/bulk", h.bulkManualMarkAttendance)
}

// MountUserRoutes registers /v1/users/me/attendance before /v1/users subrouter mount.
func (h *Handler) MountUserRoutes(r chi.Router, authn func(http.Handler) http.Handler) {
	r.With(authn).Get("/v1/users/me/attendance", h.getMyAttendance)
}

func (h *Handler) syncOfflineDisabled(w http.ResponseWriter, _ *http.Request) {
	// DEC-04 V1: Fail closed before opening any DB transaction or invoking any RPC.
	httputil.HandleError(w, httputil.Forbidden("OFFLINE_SYNC_DISABLED"))
}

func (h *Handler) generateQR(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		SessionID string `json:"session_id"`
	}
	if dErr := httputil.DecodeJSON(r, &body); dErr != nil {
		httputil.HandleError(w, dErr)
		return
	}
	sessionID, pErr := uuid.Parse(body.SessionID)
	if pErr != nil {
		httputil.HandleError(w, httputil.BadRequest("Invalid session ID"))
		return
	}

	ctx := r.Context()
	var qrPayload string
	var expiresAt time.Time
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, q *sqlc.Queries) error {
		sess, sErr := q.GetSessionForQR(ctx, sessionID)
		if errors.Is(sErr, pgx.ErrNoRows) {
			return httputil.NotFound("Session not found")
		}
		if sErr != nil {
			return sErr
		}
		var dbNow time.Time
		if nErr := tx.QueryRow(ctx, `SELECT now()`).Scan(&dbNow); nErr != nil {
			return nErr
		}
		if sess.EventState != "PUBLISHED" || sess.IsLocked || !sess.EndTime.Add(24*time.Hour).After(dbNow) {
			return httputil.UnprocessableEntity("EVENT_LOCKED")
		}
		qrPayload, expiresAt = GenerateQRPayload(sessionID, sess.QrSecret, h.clock(), h.totpWindowSeconds)
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"qr_payload": qrPayload,
		"expires_at": expiresAt.Format(time.RFC3339Nano),
	})
}

type markAttendanceRequest struct {
	SessionID            string  `json:"session_id"`
	TOTPToken            string  `json:"totp_token"`
	Latitude             float64 `json:"latitude"`
	Longitude            float64 `json:"longitude"`
	DeviceID             string  `json:"device_id"`
	DeviceOS             string  `json:"device_os"`
	GPSAccuracy          float64 `json:"gps_accuracy"`
	MockLocationDetected bool    `json:"mock_location_detected"`
	AppVersion           string  `json:"app_version"`
}

func validateMarkAttendanceRequest(body markAttendanceRequest) (uuid.UUID, error) {
	sessionID, err := uuid.Parse(body.SessionID)
	if err != nil {
		return uuid.Nil, httputil.BadRequest("Invalid session ID")
	}
	if body.TOTPToken == "" {
		return uuid.Nil, httputil.BadRequest("TOTP token is required")
	}
	if body.Latitude < -90 || body.Latitude > 90 || body.Longitude < -180 || body.Longitude > 180 {
		return uuid.Nil, httputil.BadRequest("Invalid GPS coordinates")
	}
	if body.DeviceID == "" || len(body.DeviceID) > 255 {
		return uuid.Nil, httputil.BadRequest("Device ID must be between 1 and 255 characters")
	}
	if body.DeviceOS == "" || body.AppVersion == "" {
		return uuid.Nil, httputil.BadRequest("device_os and app_version are required")
	}
	if body.GPSAccuracy < 0 {
		return uuid.Nil, httputil.BadRequest("GPS accuracy must be non-negative")
	}
	return sessionID, nil
}

func (h *Handler) logAttendanceAttempt(ctx context.Context, sessionID, userID uuid.UUID, req markAttendanceRequest, isSuccess bool, reason string) {
	var failReason pgtype.Text
	if reason != "" {
		failReason = pgtype.Text{String: reason, Valid: true}
	}
	_ = database.WithSystemTx(ctx, h.pool, func(_ pgx.Tx, q *sqlc.Queries) error {
		return q.InsertAttendanceAttempt(ctx, sqlc.InsertAttendanceAttemptParams{
			SessionID:     sessionID,
			UserID:        userID,
			IsSuccess:     isSuccess,
			FailureReason: failReason,
			Latitude:      pgtype.Float8{Float64: req.Latitude, Valid: true},
			Longitude:     pgtype.Float8{Float64: req.Longitude, Valid: true},
			GpsAccuracy:   pgtype.Float8{Float64: req.GPSAccuracy, Valid: true},
			DeviceID:      pgtype.Text{String: req.DeviceID, Valid: true},
			DeviceOs:      pgtype.Text{String: req.DeviceOS, Valid: true},
			AppVersion:    pgtype.Text{String: req.AppVersion, Valid: true},
		})
	})
}

func (h *Handler) markAttendance(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body markAttendanceRequest
	if dErr := httputil.DecodeJSON(r, &body); dErr != nil {
		httputil.HandleError(w, dErr)
		return
	}
	sessionID, vErr := validateMarkAttendanceRequest(body)
	if vErr != nil {
		httputil.HandleError(w, vErr)
		return
	}

	ctx := r.Context()
	attemptSuccess := false
	attemptReason := ""
	var resp struct {
		AttendanceID  string `json:"attendance_id"`
		Status        string `json:"status"`
		PointsAwarded int    `json:"points_awarded"`
		Flagged       bool   `json:"flagged"`
	}

	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var qrSecret string
		var openAt, closeAt time.Time
		var evID uuid.UUID
		qErr := tx.QueryRow(ctx, `SELECT qr_secret, open_at, close_at, event_id FROM get_session_qr_context($1::uuid)`, sessionID).
			Scan(&qrSecret, &openAt, &closeAt, &evID)
		if errors.Is(qErr, pgx.ErrNoRows) {
			attemptReason = "SESSION_CLOSED"
			return httputil.UnprocessableEntity("SESSION_CLOSED")
		}
		if qErr != nil {
			return qErr
		}
		_ = evID

		now := h.clock().UTC()
		if now.Before(openAt) || now.After(closeAt) {
			attemptReason = "SESSION_CLOSED"
			return httputil.UnprocessableEntity("SESSION_CLOSED")
		}

		if !VerifyQRPayload(sessionID, body.TOTPToken, qrSecret, now, h.totpWindowSeconds) {
			attemptReason = "QR_EXPIRED"
			return httputil.UnprocessableEntity("QR_EXPIRED")
		}

		var attID uuid.UUID
		var status string
		var auditMetaRaw []byte
		var isNewStr pgtype.Text
		mErr := tx.QueryRow(ctx, `
			WITH rpc AS (
				SELECT * FROM mark_attendance_v5(
					$1::uuid, $2, $3::float8, $4::float8, $5, $6, $7::float8, $8::boolean, $9
				)
			)
			SELECT rpc.id, rpc.status::text, COALESCE(rpc.audit_metadata::text, '{}')::bytea, current_setting('app.attendance_is_new', true)
			FROM rpc
		`, sessionID, body.TOTPToken, body.Latitude, body.Longitude, body.DeviceID, body.DeviceOS, body.GPSAccuracy, body.MockLocationDetected, body.AppVersion).
			Scan(&attID, &status, &auditMetaRaw, &isNewStr)
		if mErr != nil {
			return mErr
		}

		if !isNewStr.Valid || isNewStr.String != "true" {
			attemptReason = "ALREADY_RECORDED"
			return httputil.Conflict("ALREADY_RECORDED", "ALREADY_RECORDED")
		}

		var meta struct {
			DeviceCollisionDetected bool `json:"device_collision_detected"`
		}
		_ = json.Unmarshal(auditMetaRaw, &meta)

		attemptSuccess = true
		resp.AttendanceID = attID.String()
		resp.Status = status
		resp.PointsAwarded = attendancePointsAwarded
		resp.Flagged = meta.DeviceCollisionDetected
		return nil
	})
	if err != nil {
		if attemptReason == "" {
			attemptReason = extractSemanticReason(err)
		}
		h.logAttendanceAttempt(ctx, sessionID, uid, body, false, attemptReason)
		httputil.HandleError(w, maskLocationVerificationError(ctx, h.logger, err))
		return
	}
	h.logAttendanceAttempt(ctx, sessionID, uid, body, attemptSuccess, "")
	httputil.WriteJSON(w, http.StatusCreated, resp)
}

func extractSemanticReason(err error) string {
	var domErr *httputil.DomainError
	if errors.As(err, &domErr) {
		return domErr.Code
	}
	if mapped := database.MapError(err); mapped != nil && mapped.Code != "" {
		return mapped.Code
	}
	return "INTERNAL_ERROR"
}

func maskLocationVerificationError(ctx context.Context, logger *slog.Logger, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && (pgErr.Code == "U0007" || pgErr.Code == "U0008") {
		if logger != nil {
			logger.InfoContext(ctx, "Location verification failed", slog.String("internal_sqlstate", pgErr.Code))
		}
		return httputil.UnprocessableEntity("LOCATION_VERIFICATION_FAILED")
	}
	return err
}

func (h *Handler) getAttendanceRoster(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eventID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	sessionID, err := uuid.Parse(strings.TrimSpace(r.URL.Query().Get("session_id")))
	if err != nil {
		httputil.HandleError(w, httputil.BadRequest("session_id must be a valid UUID"))
		return
	}
	limit := httputil.ParseLimit(r, 50, 100)
	filterStatus := strings.TrimSpace(r.URL.Query().Get("filter_status"))
	if filterStatus == "" {
		filterStatus = "ALL"
	}
	switch filterStatus {
	case "ALL", "UNMARKED", "PRESENT", "ABSENT", "EXCUSED":
	default:
		httputil.HandleError(w, httputil.BadRequest("Invalid filter_status"))
		return
	}
	var cursorID pgtype.UUID
	if rawCursor := strings.TrimSpace(r.URL.Query().Get("cursor")); rawCursor != "" {
		parsed, pErr := uuid.Parse(rawCursor)
		if pErr != nil {
			httputil.HandleError(w, httputil.BadRequest("Invalid cursor"))
			return
		}
		cursorID = pgtype.UUID{Bytes: parsed, Valid: true}
	}
	var searchPattern, exactSearch pgtype.Text
	if rawSearch := strings.TrimSpace(r.URL.Query().Get("search")); rawSearch != "" {
		searchPattern = pgtype.Text{String: "%" + strings.ToLower(rawSearch) + "%", Valid: true}
		exactSearch = pgtype.Text{String: rawSearch, Valid: true}
	}

	ctx := r.Context()
	var out map[string]any
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, q *sqlc.Queries) error {
		sessEvID, sErr := q.GetSessionEventID(ctx, sessionID)
		if errors.Is(sErr, pgx.ErrNoRows) {
			return httputil.NotFound("Session not found")
		}
		if sErr != nil {
			return sErr
		}
		if sessEvID != eventID {
			return httputil.NotFound("Session not found in this event")
		}

		var total, present, absent, excused int64
		if cErr := tx.QueryRow(ctx, `
			SELECT
				COUNT(*)::bigint AS total,
				COUNT(CASE WHEN ar.status = 'PRESENT' THEN 1 END)::bigint AS present,
				COUNT(CASE WHEN ar.status = 'ABSENT' THEN 1 END)::bigint AS absent,
				COUNT(CASE WHEN ar.status = 'EXCUSED' THEN 1 END)::bigint AS excused
			FROM event_registrations er
			LEFT JOIN attendance_records ar
				ON ar.session_id = $1 AND ar.user_id = er.user_id
			WHERE er.event_id = $2
				AND er.deleted_at IS NULL
				AND er.registration_status = 'REGISTERED'
		`, sessionID, eventID).Scan(&total, &present, &absent, &excused); cErr != nil {
			return cErr
		}
		unmarked := total - (present + absent + excused)
		if unmarked < 0 {
			unmarked = 0
		}

		rows, qErr := tx.Query(ctx, `
			SELECT
				er.id, er.user_id, COALESCE(u.full_name, 'Unknown'), u.email, er.registered_at,
				er.team_id, t.name,
				ar.id, ar.session_id, ar.status::text, ar.method::text, ar.marked_at, ar.marked_by,
				ar.audit_metadata::text, m.full_name
			FROM event_registrations er
			JOIN users u ON er.user_id = u.id
			LEFT JOIN teams t ON er.team_id = t.id
			LEFT JOIN attendance_records ar ON ar.session_id = $1 AND ar.user_id = er.user_id
			LEFT JOIN users m ON ar.marked_by = m.id
			WHERE er.event_id = $2
				AND er.deleted_at IS NULL
				AND er.registration_status = 'REGISTERED'
				AND (
					$3::text IS NULL OR
					LOWER(u.full_name) LIKE $3::text OR
					LOWER(u.email) LIKE $3::text OR
					er.id::text = $4::text OR
					er.user_id::text = $4::text
				)
				AND (
					$5::text = 'ALL' OR
					($5::text = 'UNMARKED' AND ar.id IS NULL) OR
					($5::text = 'PRESENT' AND ar.status = 'PRESENT') OR
					($5::text = 'ABSENT' AND ar.status = 'ABSENT') OR
					($5::text = 'EXCUSED' AND ar.status = 'EXCUSED')
				)
				AND ($6::uuid IS NULL OR er.id > $6::uuid)
			ORDER BY er.id ASC
			LIMIT $7
		`, sessionID, eventID, searchPattern, exactSearch, filterStatus, cursorID, limit+1)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()

		data := make([]map[string]any, 0, limit)
		hasMore := false
		var nextCursor *string
		for rows.Next() {
			var regID, memberID uuid.UUID
			var fullName, email string
			var regAt pgtype.Timestamptz
			var teamID, attID, attSessionID, markedBy pgtype.UUID
			var teamName, attStatus, attMethod, auditMetaStr, markerName pgtype.Text
			var markedAt pgtype.Timestamptz
			if sErr := rows.Scan(
				&regID, &memberID, &fullName, &email, &regAt,
				&teamID, &teamName,
				&attID, &attSessionID, &attStatus, &attMethod, &markedAt, &markedBy,
				&auditMetaStr, &markerName,
			); sErr != nil {
				return sErr
			}
			if len(data) == limit {
				hasMore = true
				break
			}
			var teamIDVal, teamNameVal, attRecVal any
			if teamID.Valid {
				teamIDVal = uuid.UUID(teamID.Bytes).String()
			}
			if teamName.Valid {
				teamNameVal = teamName.String
			}
			if attID.Valid {
				var auditMeta any
				if auditMetaStr.Valid && auditMetaStr.String != "" {
					_ = json.Unmarshal([]byte(auditMetaStr.String), &auditMeta)
				}
				var markerObj, markedByVal any
				if markedBy.Valid {
					mbStr := uuid.UUID(markedBy.Bytes).String()
					markedByVal = mbStr
					mn := "Admin"
					if markerName.Valid && markerName.String != "" {
						mn = markerName.String
					}
					markerObj = map[string]any{"id": mbStr, "fullName": mn}
				}
				attRecVal = map[string]any{
					"id":            uuid.UUID(attID.Bytes).String(),
					"sessionId":     uuid.UUID(attSessionID.Bytes).String(),
					"userId":        memberID.String(),
					"markedBy":      markedByVal,
					"markedAt":      formatTime(markedAt),
					"method":        attMethod.String,
					"status":        attStatus.String,
					"auditMetadata": auditMeta,
					"marker":        markerObj,
				}
			}
			regIDStr := regID.String()
			data = append(data, map[string]any{
				"registrationId":   regIDStr,
				"userId":           memberID.String(),
				"fullName":         fullName,
				"email":            email,
				"registeredAt":     formatTime(regAt),
				"teamId":           teamIDVal,
				"teamName":         teamNameVal,
				"attendanceRecord": attRecVal,
			})
		}
		if rErr := rows.Err(); rErr != nil {
			return rErr
		}
		if hasMore && len(data) > 0 {
			last := data[len(data)-1]["registrationId"].(string)
			nextCursor = &last
		}
		out = map[string]any{
			"data": data,
			"summary": map[string]int64{
				"total":    total,
				"present":  present,
				"absent":   absent,
				"unmarked": unmarked,
				"excused":  excused,
			},
			"pagination": map[string]any{
				"next_cursor": nextCursor,
				"has_more":    hasMore,
			},
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

func (h *Handler) getEventAttendance(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eventID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	limit := httputil.ParseLimit(r, 20, 100)
	var cursorID pgtype.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("cursor")); raw != "" {
		parsed, pErr := uuid.Parse(raw)
		if pErr != nil {
			httputil.HandleError(w, httputil.BadRequest("Invalid cursor"))
			return
		}
		cursorID = pgtype.UUID{Bytes: parsed, Valid: true}
	}
	var filterSessionID pgtype.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("filter_session_id")); raw != "" {
		parsed, pErr := uuid.Parse(raw)
		if pErr != nil {
			httputil.HandleError(w, httputil.BadRequest("Invalid filter_session_id"))
			return
		}
		filterSessionID = pgtype.UUID{Bytes: parsed, Valid: true}
	}
	var filterStatus pgtype.Text
	if raw := strings.TrimSpace(r.URL.Query().Get("filter_status")); raw != "" {
		switch raw {
		case "PRESENT", "ABSENT", "EXCUSED":
			filterStatus = pgtype.Text{String: raw, Valid: true}
		default:
			httputil.HandleError(w, httputil.BadRequest("Invalid filter_status"))
			return
		}
	}
	var filterFlagged pgtype.Bool
	if raw := strings.TrimSpace(r.URL.Query().Get("filter_flagged")); raw != "" {
		b, pErr := strconv.ParseBool(raw)
		if pErr != nil {
			httputil.HandleError(w, httputil.BadRequest("Invalid filter_flagged"))
			return
		}
		filterFlagged = pgtype.Bool{Bool: b, Valid: true}
	}

	ctx := r.Context()
	var records []map[string]any
	var nextCursor *string
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var cursorMarkedAt pgtype.Timestamptz
		if cursorID.Valid {
			if cErr := tx.QueryRow(ctx, `SELECT marked_at FROM attendance_records WHERE id = $1`, cursorID).Scan(&cursorMarkedAt); cErr != nil && !errors.Is(cErr, pgx.ErrNoRows) {
				return cErr
			}
		}

		rows, qErr := tx.Query(ctx, `
			SELECT ar.id, ar.session_id, ar.user_id, ar.status::text, ar.method::text,
			       ar.marked_at, ar.marked_by, COALESCE(ar.audit_metadata::text, 'null'),
			       u.id, u.full_name, u.email
			FROM attendance_records ar
			JOIN attendance_sessions s ON s.id = ar.session_id
			JOIN users u ON u.id = ar.user_id
			WHERE s.event_id = $1
				AND ($2::uuid IS NULL OR ar.session_id = $2::uuid)
				AND ($3::text IS NULL OR ar.status::text = $3::text)
				AND (
					$4::boolean IS NULL OR
					($4::boolean = true AND COALESCE((ar.audit_metadata->>'device_collision_detected')::boolean, false) = true) OR
					($4::boolean = false AND COALESCE((ar.audit_metadata->>'device_collision_detected')::boolean, false) = false)
				)
				AND ($5::timestamptz IS NULL OR (ar.marked_at, ar.id) < ($5::timestamptz, $6::uuid))
			ORDER BY ar.marked_at DESC, ar.id DESC
			LIMIT $7
		`, eventID, filterSessionID, filterStatus, filterFlagged, cursorMarkedAt, cursorID, limit+1)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()

		records = make([]map[string]any, 0, limit)
		for rows.Next() {
			var id, sessID, userID, uID uuid.UUID
			var status, method, auditMetaStr, fullName, email string
			var markedAt pgtype.Timestamptz
			var markedBy pgtype.UUID
			if sErr := rows.Scan(&id, &sessID, &userID, &status, &method, &markedAt, &markedBy, &auditMetaStr, &uID, &fullName, &email); sErr != nil {
				return sErr
			}
			if len(records) == limit {
				last := records[len(records)-1]["id"].(string)
				nextCursor = &last
				break
			}
			var auditMeta any
			_ = json.Unmarshal([]byte(auditMetaStr), &auditMeta)
			var markedByVal any
			if markedBy.Valid {
				markedByVal = uuid.UUID(markedBy.Bytes).String()
			}
			records = append(records, map[string]any{
				"id":            id.String(),
				"sessionId":     sessID.String(),
				"userId":        userID.String(),
				"status":        status,
				"method":        method,
				"markedAt":      formatTime(markedAt),
				"markedBy":      markedByVal,
				"auditMetadata": auditMeta,
				"user": map[string]any{
					"id":       uID.String(),
					"fullName": fullName,
					"email":    email,
				},
			})
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	resp := map[string]any{"data": records}
	if nextCursor != nil {
		resp["nextCursor"] = *nextCursor
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

// sanitizeCSVCell prevents CSV/spreadsheet formula injection (L8), including leading
// control characters (\t, \r, \n), whitespace-padded formulas, and Unicode full-width operators.
func sanitizeCSVCell(val string) string {
	if val == "" {
		return val
	}
	firstRune, _ := utf8.DecodeRuneInString(val)
	if firstRune == '\t' || firstRune == '\r' || firstRune == '\n' || firstRune < 0x20 {
		return "'" + val
	}
	trimmed := strings.TrimLeftFunc(val, func(r rune) bool {
		return unicode.IsSpace(r) || r < 0x20
	})
	if trimmed == "" {
		return val
	}
	lead, _ := utf8.DecodeRuneInString(trimmed)
	switch lead {
	case '=', '+', '-', '@', '\uFF1D', '\uFF0B', '\uFF0D', '\uFF20', '\u2212':
		return "'" + val
	}
	return val
}

func (h *Handler) exportEventAttendance(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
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
	tmpFile, err := os.CreateTemp("", "nst-attendance-export-*.csv")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	tmpPath := tmpFile.Name()
	defer func() {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
	}()

	cw := csv.NewWriter(tmpFile)
	if wErr := cw.Write([]string{"user_name", "user_email", "session_title", "status", "method", "marked_at"}); wErr != nil {
		httputil.HandleError(w, wErr)
		return
	}

	// Stage the complete export inside a single REPEATABLE READ READ ONLY transaction so all
	// batches observe a consistent snapshot and partial failures never return HTTP 200.
	err = database.WithUserContextReadOnlyTx(ctx, h.pool, uid, func(tx pgx.Tx, q *sqlc.Queries) error {
		sessions, sErr := q.ListEventSessionsForExport(ctx, eventID)
		if sErr != nil {
			return sErr
		}
		if len(sessions) == 0 {
			return nil
		}
		sessionTitles := make(map[uuid.UUID]string, len(sessions))
		pgSessionIDs := make([]pgtype.UUID, len(sessions))
		for i, s := range sessions {
			sessionTitles[s.ID] = s.Title
			pgSessionIDs[i] = pgtype.UUID{Bytes: s.ID, Valid: true}
		}

		const batchSize = 500
		var cursorID pgtype.UUID
		var cursorMarkedAt pgtype.Timestamptz
		for {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			fetched := 0
			rows, qErr := tx.Query(ctx, `
				SELECT ar.id, ar.session_id, ar.status::text, ar.method::text, ar.marked_at, u.full_name, u.email
				FROM attendance_records ar
				JOIN users u ON u.id = ar.user_id
				WHERE ar.session_id = ANY($1::uuid[])
					AND ($2::timestamptz IS NULL OR (ar.marked_at, ar.id) > ($2::timestamptz, $3::uuid))
				ORDER BY ar.marked_at ASC, ar.id ASC
				LIMIT $4
			`, pgSessionIDs, cursorMarkedAt, cursorID, batchSize)
			if qErr != nil {
				return qErr
			}
			for rows.Next() {
				var id, sessID uuid.UUID
				var status, method, fullName, email string
				var markedAt pgtype.Timestamptz
				if sErr := rows.Scan(&id, &sessID, &status, &method, &markedAt, &fullName, &email); sErr != nil {
					rows.Close()
					return sErr
				}
				if wErr := cw.Write([]string{
					sanitizeCSVCell(fullName),
					sanitizeCSVCell(email),
					sanitizeCSVCell(sessionTitles[sessID]),
					status,
					method,
					formatTime(markedAt),
				}); wErr != nil {
					rows.Close()
					return wErr
				}
				cursorID = pgtype.UUID{Bytes: id, Valid: true}
				cursorMarkedAt = markedAt
				fetched++
			}
			rErr := rows.Err()
			rows.Close()
			if rErr != nil {
				return rErr
			}
			if fetched < batchSize {
				break
			}
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	cw.Flush()
	if cErr := cw.Error(); cErr != nil {
		httputil.HandleError(w, cErr)
		return
	}
	stat, err := tmpFile.Stat()
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	if _, err := tmpFile.Seek(0, io.SeekStart); err != nil {
		httputil.HandleError(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="attendance-export-%s.csv"`, eventID.String()))
	w.Header().Set("Content-Length", strconv.FormatInt(stat.Size(), 10))
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, tmpFile)
}

func (h *Handler) getMyAttendance(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	limit := httputil.ParseLimit(r, 20, 100)
	var cursorID pgtype.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("cursor")); raw != "" {
		parsed, pErr := uuid.Parse(raw)
		if pErr != nil {
			httputil.HandleError(w, httputil.BadRequest("Invalid cursor"))
			return
		}
		cursorID = pgtype.UUID{Bytes: parsed, Valid: true}
	}
	var filterEventID pgtype.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("filter_event_id")); raw != "" {
		parsed, pErr := uuid.Parse(raw)
		if pErr != nil {
			httputil.HandleError(w, httputil.BadRequest("Invalid filter_event_id"))
			return
		}
		filterEventID = pgtype.UUID{Bytes: parsed, Valid: true}
	}

	ctx := r.Context()
	var records []map[string]any
	var nextCursor *string
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var cursorMarkedAt pgtype.Timestamptz
		if cursorID.Valid {
			if cErr := tx.QueryRow(ctx, `SELECT marked_at FROM attendance_records WHERE id = $1`, cursorID).Scan(&cursorMarkedAt); cErr != nil && !errors.Is(cErr, pgx.ErrNoRows) {
				return cErr
			}
		}

		rows, qErr := tx.Query(ctx, `
			SELECT ar.id, ar.session_id, ar.user_id, ar.status::text, ar.method::text, ar.marked_at,
			       s.title, s.event_id, s.start_time, s.end_time, e.title
			FROM attendance_records ar
			JOIN attendance_sessions s ON s.id = ar.session_id
			JOIN events e ON e.id = s.event_id
			WHERE ar.user_id = $1
				AND ($2::uuid IS NULL OR s.event_id = $2::uuid)
				AND ($3::timestamptz IS NULL OR (ar.marked_at, ar.id) < ($3::timestamptz, $4::uuid))
			ORDER BY ar.marked_at DESC, ar.id DESC
			LIMIT $5
		`, uid, filterEventID, cursorMarkedAt, cursorID, limit+1)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()

		records = make([]map[string]any, 0, limit)
		for rows.Next() {
			var id, sessID, userID, evID uuid.UUID
			var status, method, sessTitle, evTitle string
			var markedAt, sessStart, sessEnd pgtype.Timestamptz
			if sErr := rows.Scan(&id, &sessID, &userID, &status, &method, &markedAt, &sessTitle, &evID, &sessStart, &sessEnd, &evTitle); sErr != nil {
				return sErr
			}
			if len(records) == limit {
				last := records[len(records)-1]["id"].(string)
				nextCursor = &last
				break
			}
			records = append(records, map[string]any{
				"id":        id.String(),
				"sessionId": sessID.String(),
				"userId":    userID.String(),
				"status":    status,
				"method":    method,
				"markedAt":  formatTime(markedAt),
				"session": map[string]any{
					"id":        sessID.String(),
					"eventId":   evID.String(),
					"title":     sessTitle,
					"startTime": formatTime(sessStart),
					"endTime":   formatTime(sessEnd),
					"event":     map[string]any{"title": evTitle},
				},
			})
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	resp := map[string]any{"data": records}
	if nextCursor != nil {
		resp["nextCursor"] = *nextCursor
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func checkManualAttendanceEventLifecycle(ctx context.Context, tx pgx.Tx, q *sqlc.Queries, sessionID, eventID uuid.UUID, reason string) error {
	lc, err := q.GetSessionEventLifecycle(ctx, sessionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return httputil.NotFound("Session not found")
	}
	if err != nil {
		return err
	}
	if lc.EventID != eventID {
		return httputil.NotFound("Session not found in this event")
	}
	if lc.EventState == "CANCELLED" {
		return httputil.UnprocessableEntity("EVENT_CANCELLED")
	}
	var dbNow time.Time
	if nErr := tx.QueryRow(ctx, `SELECT now()`).Scan(&dbNow); nErr != nil {
		return nErr
	}
	isEffectiveLocked := lc.IsLocked || lc.EventState == "COMPLETED" || lc.EventState == "ARCHIVED" || !lc.EndTime.Add(24*time.Hour).After(dbNow)
	if isEffectiveLocked {
		if reason == "" {
			return httputil.UnprocessableEntity("REASON_REQUIRED_FOR_LOCKED_EVENT")
		}
		return nil
	}
	if lc.EventState != "PUBLISHED" {
		return httputil.UnprocessableEntity("EVENT_LOCKED")
	}
	return nil
}

func (h *Handler) manualMarkAttendance(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eventID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		SessionID string `json:"session_id"`
		UserID    string `json:"user_id"`
		Status    string `json:"status"`
		Reason    string `json:"reason"`
	}
	if dErr := httputil.DecodeJSON(r, &body); dErr != nil {
		httputil.HandleError(w, dErr)
		return
	}
	sessionID, sErr := uuid.Parse(body.SessionID)
	targetUserID, uErr := uuid.Parse(body.UserID)
	if sErr != nil || uErr != nil {
		httputil.HandleError(w, httputil.BadRequest("session_id and user_id must be valid UUIDs"))
		return
	}
	status := body.Status
	if status == "" {
		status = "PRESENT"
	}
	if status != "PRESENT" && status != "ABSENT" {
		httputil.HandleError(w, httputil.BadRequest("status must be PRESENT or ABSENT"))
		return
	}
	reason := strings.TrimSpace(body.Reason)

	ctx := r.Context()
	var record map[string]any
	isNew := false
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, q *sqlc.Queries) error {
		if lErr := checkManualAttendanceEventLifecycle(ctx, tx, q, sessionID, eventID, reason); lErr != nil {
			return lErr
		}
		var reasonParam pgtype.Text
		if reason != "" {
			reasonParam = pgtype.Text{String: reason, Valid: true}
		}
		var recID, recSessID, recUserID uuid.UUID
		var recStatus, recMethod string
		var markedAt pgtype.Timestamptz
		var markedBy pgtype.UUID
		var isNewStr pgtype.Text
		if qErr := tx.QueryRow(ctx, `
			WITH rpc AS (
				SELECT * FROM manual_mark_attendance($1::uuid, $2::uuid, $3::text, $4::text)
			)
			SELECT rpc.id, rpc.session_id, rpc.user_id, rpc.status::text, rpc.method::text, rpc.marked_at, rpc.marked_by, current_setting('app.attendance_is_new', true)
			FROM rpc
		`, sessionID, targetUserID, status, reasonParam).
			Scan(&recID, &recSessID, &recUserID, &recStatus, &recMethod, &markedAt, &markedBy, &isNewStr); qErr != nil {
			return qErr
		}
		isNew = isNewStr.Valid && isNewStr.String == "true"
		var markedByVal any
		if markedBy.Valid {
			markedByVal = uuid.UUID(markedBy.Bytes).String()
		}
		record = map[string]any{
			"id":         recID.String(),
			"session_id": recSessID.String(),
			"user_id":    recUserID.String(),
			"status":     recStatus,
			"method":     recMethod,
			"marked_at":  formatTime(markedAt),
			"marked_by":  markedByVal,
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	code := http.StatusOK
	if isNew {
		code = http.StatusCreated
	}
	httputil.WriteJSON(w, code, record)
}

func (h *Handler) bulkManualMarkAttendance(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	eventID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		SessionID string   `json:"session_id"`
		UserIDs   []string `json:"user_ids"`
		Reason    string   `json:"reason"`
	}
	if dErr := httputil.DecodeJSON(r, &body); dErr != nil {
		httputil.HandleError(w, dErr)
		return
	}
	sessionID, sErr := uuid.Parse(body.SessionID)
	if sErr != nil {
		httputil.HandleError(w, httputil.BadRequest("Invalid session_id"))
		return
	}
	if len(body.UserIDs) < 1 || len(body.UserIDs) > 200 {
		httputil.HandleError(w, httputil.BadRequest("user_ids must contain between 1 and 200 UUIDs"))
		return
	}
	userUUIDs := make([]pgtype.UUID, len(body.UserIDs))
	for i, raw := range body.UserIDs {
		parsed, pErr := uuid.Parse(raw)
		if pErr != nil {
			httputil.HandleError(w, httputil.BadRequest("Invalid UUID in user_ids"))
			return
		}
		userUUIDs[i] = pgtype.UUID{Bytes: parsed, Valid: true}
	}
	reason := strings.TrimSpace(body.Reason)

	ctx := r.Context()
	var processed int
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, q *sqlc.Queries) error {
		if lErr := checkManualAttendanceEventLifecycle(ctx, tx, q, sessionID, eventID, reason); lErr != nil {
			return lErr
		}
		var reasonParam pgtype.Text
		if reason != "" {
			reasonParam = pgtype.Text{String: reason, Valid: true}
		}
		return tx.QueryRow(ctx, `SELECT COALESCE((bulk_manual_mark_attendance($1::uuid, $2::uuid[], $3::text)->>'processed')::int, 0)`, sessionID, userUUIDs, reasonParam).Scan(&processed)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"processed": processed, "success": true})
}

func (h *Handler) submitDispute(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		SessionID    string   `json:"session_id"`
		Reason       string   `json:"reason"`
		EvidenceURLs []string `json:"evidence_urls"`
	}
	if dErr := httputil.DecodeJSON(r, &body); dErr != nil {
		httputil.HandleError(w, dErr)
		return
	}
	sessionID, sErr := uuid.Parse(body.SessionID)
	if sErr != nil {
		httputil.HandleError(w, httputil.BadRequest("Invalid session_id"))
		return
	}
	if len(body.Reason) < 10 || len(body.Reason) > 1000 {
		httputil.HandleError(w, httputil.BadRequest("reason must be between 10 and 1000 characters"))
		return
	}
	if len(body.EvidenceURLs) > 5 {
		httputil.HandleError(w, httputil.BadRequest("At most 5 evidence_urls are allowed"))
		return
	}
	for _, rawURL := range body.EvidenceURLs {
		u, uErr := url.ParseRequestURI(rawURL)
		if uErr != nil || (u.Scheme != "http" && u.Scheme != "https") {
			httputil.HandleError(w, httputil.BadRequest("Invalid evidence URL"))
			return
		}
	}

	ctx := r.Context()
	var dispute map[string]any
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var evParam any
		if len(body.EvidenceURLs) > 0 {
			evParam = body.EvidenceURLs
		}
		var id, evID, sessID, uID uuid.UUID
		var reason, status string
		var createdAt pgtype.Timestamptz
		if qErr := tx.QueryRow(ctx, `
			SELECT id, event_id, session_id, user_id, reason, status::text, created_at
			FROM submit_attendance_dispute($1::uuid, $2, $3::text[])
		`, sessionID, body.Reason, evParam).Scan(&id, &evID, &sessID, &uID, &reason, &status, &createdAt); qErr != nil {
			return qErr
		}
		dispute = map[string]any{
			"id":         id.String(),
			"event_id":   evID.String(),
			"session_id": sessID.String(),
			"user_id":    uID.String(),
			"reason":     reason,
			"status":     status,
			"created_at": formatTime(createdAt),
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, dispute)
}

func (h *Handler) getDisputes(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	limit := httputil.ParseLimit(r, 20, 100)
	var cursorID, filterEventID, filterClubID pgtype.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("cursor")); raw != "" {
		parsed, pErr := uuid.Parse(raw)
		if pErr != nil {
			httputil.HandleError(w, httputil.BadRequest("Invalid cursor"))
			return
		}
		cursorID = pgtype.UUID{Bytes: parsed, Valid: true}
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("filter_event_id")); raw != "" {
		parsed, pErr := uuid.Parse(raw)
		if pErr != nil {
			httputil.HandleError(w, httputil.BadRequest("Invalid filter_event_id"))
			return
		}
		filterEventID = pgtype.UUID{Bytes: parsed, Valid: true}
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("filter_club_id")); raw != "" {
		parsed, pErr := uuid.Parse(raw)
		if pErr != nil {
			httputil.HandleError(w, httputil.BadRequest("Invalid filter_club_id"))
			return
		}
		filterClubID = pgtype.UUID{Bytes: parsed, Valid: true}
	}
	var filterStatus pgtype.Text
	if raw := strings.TrimSpace(r.URL.Query().Get("filter_status")); raw != "" {
		switch raw {
		case "PENDING", "APPROVED", "REJECTED":
			filterStatus = pgtype.Text{String: raw, Valid: true}
		default:
			httputil.HandleError(w, httputil.BadRequest("Invalid filter_status"))
			return
		}
	}

	ctx := r.Context()
	var disputes []map[string]any
	var nextCursor *string
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if filterClubID.Valid {
			var globalRole string
			if gErr := tx.QueryRow(ctx, `SELECT global_role::text FROM users WHERE id = $1`, uid).Scan(&globalRole); gErr != nil && !errors.Is(gErr, pgx.ErrNoRows) {
				return gErr
			}
			if globalRole != "PLATFORM_ADMIN" && globalRole != "FACULTY_ADMIN" {
				var ok bool
				if mErr := tx.QueryRow(ctx, `
					SELECT EXISTS(
						SELECT 1 FROM club_memberships
						WHERE club_id = $1 AND user_id = $2 AND deleted_at IS NULL
						  AND role IN ('CLUB_ADMIN', 'CORE_MEMBER', 'FACULTY_MENTOR')
					)
				`, filterClubID, uid).Scan(&ok); mErr != nil {
					return mErr
				}
				if !ok {
					return httputil.Forbidden("Unauthorized to view disputes for this club")
				}
			}
		}

		var cursorCreatedAt pgtype.Timestamptz
		if cursorID.Valid {
			if cErr := tx.QueryRow(ctx, `SELECT created_at FROM attendance_disputes WHERE id = $1`, cursorID).Scan(&cursorCreatedAt); cErr != nil && !errors.Is(cErr, pgx.ErrNoRows) {
				return cErr
			}
		}

		rows, qErr := tx.Query(ctx, `
			SELECT ad.id, ad.event_id, ad.session_id, ad.user_id, ad.reason, ad.status::text,
			       ad.review_notes, ad.reviewed_by, ad.created_at, u.full_name
			FROM attendance_disputes ad
			JOIN users u ON u.id = ad.user_id
			WHERE ($1::uuid IS NULL OR ad.event_id = $1::uuid)
				AND ($2::text IS NULL OR ad.status::text = $2::text)
				AND ($3::uuid IS NULL OR EXISTS (SELECT 1 FROM event_clubs ec WHERE ec.event_id = ad.event_id AND ec.club_id = $3::uuid))
				AND ($4::timestamptz IS NULL OR (ad.created_at, ad.id) < ($4::timestamptz, $5::uuid))
			ORDER BY ad.created_at DESC, ad.id DESC
			LIMIT $6
		`, filterEventID, filterStatus, filterClubID, cursorCreatedAt, cursorID, limit+1)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()

		disputes = make([]map[string]any, 0, limit)
		for rows.Next() {
			var id, evID, sessID, uID uuid.UUID
			var reason, status, fullName string
			var reviewNotes pgtype.Text
			var reviewedBy pgtype.UUID
			var createdAt pgtype.Timestamptz
			if sErr := rows.Scan(&id, &evID, &sessID, &uID, &reason, &status, &reviewNotes, &reviewedBy, &createdAt, &fullName); sErr != nil {
				return sErr
			}
			if len(disputes) == limit {
				last := disputes[len(disputes)-1]["id"].(string)
				nextCursor = &last
				break
			}
			var rnVal, rbVal any
			if reviewNotes.Valid {
				rnVal = reviewNotes.String
			}
			if reviewedBy.Valid {
				rbVal = uuid.UUID(reviewedBy.Bytes).String()
			}
			disputes = append(disputes, map[string]any{
				"id":          id.String(),
				"eventId":     evID.String(),
				"sessionId":   sessID.String(),
				"userId":      uID.String(),
				"reason":      reason,
				"status":      status,
				"reviewNotes": rnVal,
				"reviewedBy":  rbVal,
				"createdAt":   formatTime(createdAt),
				"user": map[string]any{
					"id":       uID.String(),
					"fullName": fullName,
				},
			})
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	resp := map[string]any{"data": disputes}
	if nextCursor != nil {
		resp["nextCursor"] = *nextCursor
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) resolveDispute(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	disputeID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Resolution  string `json:"resolution"`
		ReviewNotes string `json:"review_notes"`
	}
	if dErr := httputil.DecodeJSON(r, &body); dErr != nil {
		httputil.HandleError(w, dErr)
		return
	}
	if body.Resolution != "APPROVED" && body.Resolution != "REJECTED" {
		httputil.HandleError(w, httputil.BadRequest("resolution must be APPROVED or REJECTED"))
		return
	}
	if len(body.ReviewNotes) > 1000 {
		httputil.HandleError(w, httputil.BadRequest("review_notes must not exceed 1000 characters"))
		return
	}

	ctx := r.Context()
	var out map[string]any
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, q *sqlc.Queries) error {
		var notesParam pgtype.Text
		if body.ReviewNotes != "" {
			notesParam = pgtype.Text{String: body.ReviewNotes, Valid: true}
		}
		var id, evID, sessID, uID uuid.UUID
		var status string
		var reviewNotes pgtype.Text
		var reviewedBy pgtype.UUID
		if qErr := tx.QueryRow(ctx, `
			SELECT id, event_id, session_id, user_id, status::text, review_notes, reviewed_by
			FROM resolve_attendance_dispute($1::uuid, $2, $3)
		`, disputeID, body.Resolution, notesParam).Scan(&id, &evID, &sessID, &uID, &status, &reviewNotes, &reviewedBy); qErr != nil {
			return qErr
		}

		var rnVal, rbVal any
		if reviewNotes.Valid {
			rnVal = reviewNotes.String
		}
		if reviewedBy.Valid {
			rbVal = uuid.UUID(reviewedBy.Bytes).String()
		}
		out = map[string]any{
			"id":           id.String(),
			"event_id":     evID.String(),
			"session_id":   sessID.String(),
			"user_id":      uID.String(),
			"status":       status,
			"review_notes": rnVal,
			"reviewed_by":  rbVal,
		}

		dCtx, dErr := q.GetAttendanceDisputeContext(ctx, disputeID)
		if dErr == nil {
			return notifications.Enqueue(ctx, tx, notifications.EnqueueParams{
				UserID:            dCtx.UserID,
				Type:              "ATTENDANCE_DISPUTE_RESOLVED",
				Title:             "Attendance Dispute " + body.Resolution,
				Body:              fmt.Sprintf("Your dispute for %s has been %s.", dCtx.EventTitle, body.Resolution),
				PreferenceGate:    "attendance_alerts",
				IdempotencyString: "ATTENDANCE_DISPUTE_RESOLVED" + dCtx.UserID.String() + disputeID.String() + body.Resolution,
				Metadata: map[string]any{
					"schema_version": 1,
					"routing": map[string]any{
						"target":   "/attendance/disputes/" + disputeID.String(),
						"fallback": "/attendance/disputes",
						"params":   map[string]any{"dispute_id": disputeID.String()},
					},
					"entity_ids":     map[string]any{"event_id": dCtx.EventID.String(), "dispute_id": disputeID.String()},
					"action_payload": map[string]any{"status": body.Resolution},
				},
			})
		}
		if !errors.Is(dErr, pgx.ErrNoRows) {
			return dErr
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

func (h *Handler) reviewFlagged(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	attID, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}

	ctx := r.Context()
	var out map[string]any
	err = database.WithUserContextTx(ctx, h.pool, uid, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var id, sessID, uID uuid.UUID
		var status, method string
		var auditMetaStr string
		if qErr := tx.QueryRow(ctx, `
			SELECT id, session_id, user_id, status::text, method::text, COALESCE(audit_metadata::text, 'null')
			FROM review_flagged_attendance($1::uuid)
		`, attID).Scan(&id, &sessID, &uID, &status, &method, &auditMetaStr); qErr != nil {
			return qErr
		}
		var auditMeta any
		_ = json.Unmarshal([]byte(auditMetaStr), &auditMeta)
		out = map[string]any{
			"id":             id.String(),
			"session_id":     sessID.String(),
			"user_id":        uID.String(),
			"status":         status,
			"method":         method,
			"audit_metadata": auditMeta,
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, mapReviewFlaggedError(err))
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

func mapReviewFlaggedError(err error) error {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "UNAUTHORIZED_REVIEWER"), strings.Contains(msg, "UNAUTHORIZED"), strings.Contains(msg, "permission denied"):
		return httputil.Forbidden("Forbidden")
	case strings.Contains(msg, "ATTENDANCE_NOT_FOUND"):
		return httputil.NotFound("Attendance record not found")
	case strings.Contains(msg, "ATTENDANCE_NOT_FLAGGED"):
		return httputil.BadRequest("Attendance is not flagged for collision")
	default:
		return err
	}
}

func formatTime(ts pgtype.Timestamptz) string {
	if !ts.Valid {
		return ""
	}
	return ts.Time.UTC().Format(time.RFC3339Nano)
}
