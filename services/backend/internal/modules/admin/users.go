package admin

import (
	"encoding/csv"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/httputil"
)

func (h *Handler) listUsers(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	limit := httputil.ParseLimit(r, 20, 200)
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	if search == "" {
		search = strings.TrimSpace(r.URL.Query().Get("search"))
	}
	roleFilter := strings.TrimSpace(r.URL.Query().Get("role"))
	scope := strings.TrimSpace(r.URL.Query().Get("scope"))
	cursorStr := strings.TrimSpace(r.URL.Query().Get("cursor"))
	var cursorID uuid.UUID
	if cursorStr != "" {
		parsed, pErr := uuid.Parse(cursorStr)
		if pErr != nil {
			httputil.HandleError(w, httputil.BadRequest("Invalid cursor UUID"))
			return
		}
		cursorID = parsed
	}
	ctx := r.Context()
	var items []map[string]any
	var nextCursor any
	var platformAdminCount int64
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		if cErr := tx.QueryRow(ctx, `SELECT COUNT(*)::bigint FROM users WHERE global_role = 'PLATFORM_ADMIN' AND deleted_at IS NULL`).Scan(&platformAdminCount); cErr != nil {
			return cErr
		}
		q := `
			SELECT u.id, u.email, u.full_name, u.global_role::text, u.security_version, u.created_at,
				ap.batch_id, ap.assignment_source::text, ap.assigned_at,
				b.program_id, b.admission_year, b.graduation_year,
				p.name, p.code
			FROM users u
			LEFT JOIN user_academic_profiles ap ON ap.user_id = u.id
			LEFT JOIN academic_batches b ON b.id = ap.batch_id
			LEFT JOIN academic_programs p ON p.id = b.program_id
			WHERE u.deleted_at IS NULL
		`
		args := []any{}
		idx := 1
		if scope == "administrators" {
			q += ` AND (u.global_role IN ('PLATFORM_ADMIN', 'FACULTY_ADMIN', 'FACULTY_MENTOR') OR EXISTS (SELECT 1 FROM club_memberships cm WHERE cm.user_id = u.id AND cm.role = 'CLUB_ADMIN' AND cm.deleted_at IS NULL))`
		}
		if search != "" {
			q += ` AND (u.email ILIKE $` + strconv.Itoa(idx) + ` OR u.full_name ILIKE $` + strconv.Itoa(idx) + `)`
			args = append(args, "%"+search+"%")
			idx++
		}
		if roleFilter != "" && roleFilter != "ALL" {
			q += ` AND u.global_role::text = $` + strconv.Itoa(idx)
			args = append(args, roleFilter)
			idx++
		}
		if cursorID != uuid.Nil {
			var curCreated time.Time
			if cErr := tx.QueryRow(ctx, `SELECT created_at FROM users WHERE id = $1`, cursorID).Scan(&curCreated); cErr != nil {
				if errors.Is(cErr, pgx.ErrNoRows) {
					return httputil.BadRequest("Invalid cursor UUID")
				}
				return cErr
			}
			q += ` AND (u.created_at, u.id) < ($` + strconv.Itoa(idx) + `, $` + strconv.Itoa(idx+1) + `)`
			args = append(args, curCreated, cursorID)
			idx += 2
		}
		q += ` ORDER BY u.created_at DESC, u.id DESC LIMIT $` + strconv.Itoa(idx)
		args = append(args, limit+1)
		rows, qErr := tx.Query(ctx, q, args...)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0, limit+1)
		userIDs := make([]uuid.UUID, 0, limit+1)
		for rows.Next() {
			var id uuid.UUID
			var email, fullName, role string
			var secVer int32
			var createdAt time.Time
			var batchID, programID pgtype.UUID
			var assignSrc, progName, progCode pgtype.Text
			var assignAt pgtype.Timestamptz
			var admYear, gradYear pgtype.Int4
			if sErr := rows.Scan(&id, &email, &fullName, &role, &secVer, &createdAt,
				&batchID, &assignSrc, &assignAt,
				&programID, &admYear, &gradYear,
				&progName, &progCode,
			); sErr != nil {
				return sErr
			}
			var acadProfile any
			if batchID.Valid {
				var assignAtStr any
				if assignAt.Valid {
					assignAtStr = assignAt.Time.UTC().Format(time.RFC3339Nano)
				}
				acadProfile = map[string]any{
					"batchId":          uuid.UUID(batchID.Bytes).String(),
					"assignmentSource": nullableText(assignSrc),
					"assignedAt":       assignAtStr,
					"batch": map[string]any{
						"id":             uuid.UUID(batchID.Bytes).String(),
						"programId":      nullableUUID(programID),
						"admissionYear":  admYear.Int32,
						"graduationYear": gradYear.Int32,
						"program": map[string]any{
							"id":   nullableUUID(programID),
							"name": nullableText(progName),
							"code": nullableText(progCode),
						},
					},
				}
			}
			items = append(items, map[string]any{
				"id":               id.String(),
				"email":            email,
				"fullName":         fullName,
				"full_name":        fullName,
				"globalRole":       role,
				"global_role":      role,
				"security_version": secVer,
				"createdAt":        createdAt.UTC().Format(time.RFC3339Nano),
				"created_at":       createdAt.UTC().Format(time.RFC3339Nano),
				"academicProfile":  acadProfile,
				"clubMemberships":  []map[string]any{},
			})
			userIDs = append(userIDs, id)
		}
		if rErr := rows.Err(); rErr != nil {
			rows.Close()
			return rErr
		}
		rows.Close()
		if len(items) > limit {
			items = items[:limit]
			userIDs = userIDs[:limit]
			nextCursor = items[limit-1]["id"]
		}
		if len(userIDs) > 0 {
			mRows, mErr := tx.Query(ctx, `
				SELECT cm.id, cm.user_id, cm.role::text, c.id, c.name
				FROM club_memberships cm
				JOIN clubs c ON c.id = cm.club_id
				WHERE cm.user_id = ANY($1::uuid[]) AND cm.deleted_at IS NULL AND c.deleted_at IS NULL
				ORDER BY c.name ASC
			`, userIDs)
			if mErr != nil {
				return mErr
			}
			defer mRows.Close()
			byUser := make(map[string][]map[string]any, len(userIDs))
			for mRows.Next() {
				var mid, muid, cid uuid.UUID
				var mrole, cname string
				if sErr := mRows.Scan(&mid, &muid, &mrole, &cid, &cname); sErr != nil {
					return sErr
				}
				key := muid.String()
				byUser[key] = append(byUser[key], map[string]any{
					"id":   mid.String(),
					"role": mrole,
					"club": map[string]any{"id": cid.String(), "name": cname},
				})
			}
			if rErr := mRows.Err(); rErr != nil {
				return rErr
			}
			for _, item := range items {
				if mems, ok := byUser[item["id"].(string)]; ok {
					item["clubMemberships"] = mems
				}
			}
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"data": items,
		"pagination": map[string]any{
			"next_cursor": nextCursor,
		},
		"platform_admin_count": platformAdminCount,
	})
}

func (h *Handler) getUser(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	targetID, err := httputil.ParseUUIDParam(r, "userId")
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
		var email, fullName, role string
		var secVer int32
		var createdAt time.Time
		if qErr := tx.QueryRow(ctx, `SELECT email, full_name, global_role::text, security_version, created_at FROM users WHERE id = $1`, targetID).
			Scan(&email, &fullName, &role, &secVer, &createdAt); qErr != nil {
			if errors.Is(qErr, pgx.ErrNoRows) {
				return httputil.NotFound("User not found")
			}
			return qErr
		}
		mems := make([]map[string]any, 0)
		mRows, mErr := tx.Query(ctx, `
			SELECT cm.id, cm.role::text, c.id, c.name
			FROM club_memberships cm
			JOIN clubs c ON c.id = cm.club_id
			WHERE cm.user_id = $1 AND cm.deleted_at IS NULL AND c.deleted_at IS NULL
			ORDER BY c.name ASC
		`, targetID)
		if mErr != nil {
			return mErr
		}
		defer mRows.Close()
		for mRows.Next() {
			var mid, cid uuid.UUID
			var mrole, cname string
			if sErr := mRows.Scan(&mid, &mrole, &cid, &cname); sErr != nil {
				return sErr
			}
			mems = append(mems, map[string]any{
				"id":   mid.String(),
				"role": mrole,
				"club": map[string]any{"id": cid.String(), "name": cname},
			})
		}
		if rErr := mRows.Err(); rErr != nil {
			return rErr
		}
		resp = map[string]any{
			"id":               targetID.String(),
			"email":            email,
			"fullName":         fullName,
			"full_name":        fullName,
			"globalRole":       role,
			"global_role":      role,
			"security_version": secVer,
			"createdAt":        createdAt.UTC().Format(time.RFC3339Nano),
			"created_at":       createdAt.UTC().Format(time.RFC3339Nano),
			"clubMemberships":  mems,
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) updateUserRole(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	targetID, err := httputil.ParseUUIDParam(r, "userId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Role string `json:"role"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	if !isValidGlobalRole(body.Role) {
		httputil.HandleError(w, httputil.BadRequest("Invalid global role"))
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		tag, uErr := tx.Exec(ctx, `UPDATE users SET global_role = $2::"GlobalRole", updated_at = now() WHERE id = $1`, targetID, body.Role)
		if uErr != nil {
			return uErr
		}
		if tag.RowsAffected() == 0 {
			return httputil.NotFound("User not found")
		}
		if _, sErr := tx.Exec(ctx, `SELECT increment_user_security_version($1::uuid)`, targetID); sErr != nil {
			return sErr
		}
		_, rErr := tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`, targetID)
		return rErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"id": targetID.String(), "global_role": body.Role})
}

func (h *Handler) provisionUser(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Email      string `json:"email"`
		FullName   string `json:"full_name"`
		FullNameCC string `json:"fullName"`
		GlobalRole string `json:"global_role"`
		GlobalCC   string `json:"globalRole"`
		ClubID     string `json:"club_id"`
		ClubIDCC   string `json:"clubId"`
		ClubRole   string `json:"club_role"`
		ClubRoleCC string `json:"clubRole"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	body.Email = strings.TrimSpace(strings.ToLower(body.Email))
	fullName := strings.TrimSpace(body.FullName)
	if fullName == "" {
		fullName = strings.TrimSpace(body.FullNameCC)
	}
	role := strings.TrimSpace(body.GlobalRole)
	if role == "" {
		role = strings.TrimSpace(body.GlobalCC)
	}
	if role == "" {
		role = "STUDENT"
		if strings.TrimSpace(body.ClubID) == "" && strings.TrimSpace(body.ClubIDCC) == "" {
			role = "FACULTY_MENTOR"
		}
	}
	clubIDStr := strings.TrimSpace(body.ClubID)
	if clubIDStr == "" {
		clubIDStr = strings.TrimSpace(body.ClubIDCC)
	}
	clubRole := strings.TrimSpace(body.ClubRole)
	if clubRole == "" {
		clubRole = strings.TrimSpace(body.ClubRoleCC)
	}
	if !strings.Contains(body.Email, "@") || !isValidGlobalRole(role) {
		httputil.HandleError(w, httputil.BadRequest("valid email and globalRole are required"))
		return
	}
	var clubID uuid.UUID
	if clubIDStr != "" {
		parsed, pErr := uuid.Parse(clubIDStr)
		if pErr != nil || parsed == uuid.Nil {
			httputil.HandleError(w, httputil.BadRequest("invalid clubId"))
			return
		}
		clubID = parsed
		if clubRole == "" {
			clubRole = "CLUB_ADMIN"
		}
	}
	ctx := r.Context()
	var id uuid.UUID
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		if qErr := tx.QueryRow(ctx, `
			INSERT INTO users (id, google_sub, email, full_name, global_role, updated_at)
			VALUES (gen_random_uuid(), $1, $2, $3, $4::"GlobalRole", now())
			ON CONFLICT (email) DO UPDATE SET
				global_role = CASE WHEN EXCLUDED.global_role::text <> 'STUDENT' THEN EXCLUDED.global_role ELSE users.global_role END,
				updated_at = now()
			RETURNING id
		`, "provisioned:"+uuid.New().String(), body.Email, fullName, role).Scan(&id); qErr != nil {
			return qErr
		}
		if clubID != uuid.Nil {
			if _, mErr := tx.Exec(ctx, `
				INSERT INTO club_memberships (id, user_id, club_id, role, updated_at)
				VALUES (gen_random_uuid(), $1, $2, $3::"ClubRole", now())
				ON CONFLICT (user_id, club_id) DO UPDATE SET role = EXCLUDED.role, deleted_at = NULL, updated_at = now()
			`, id, clubID, clubRole); mErr != nil {
				return mErr
			}
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{
		"id":          id.String(),
		"email":       body.Email,
		"globalRole":  role,
		"global_role": role,
	})
}

func (h *Handler) getUserSessions(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	targetID, err := httputil.ParseUUIDParam(r, "userId")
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
		rows, qErr := tx.Query(ctx, `SELECT id, family_id, user_agent, ip_address, expires_at, revoked_at, created_at FROM refresh_tokens WHERE user_id = $1 ORDER BY created_at DESC LIMIT 50`, targetID)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id, famID uuid.UUID
			var ua, ip pgtype.Text
			var exp, created time.Time
			var rev pgtype.Timestamptz
			if sErr := rows.Scan(&id, &famID, &ua, &ip, &exp, &rev, &created); sErr != nil {
				return sErr
			}
			var revAt any
			if rev.Valid {
				revAt = rev.Time.UTC().Format(time.RFC3339Nano)
			}
			items = append(items, map[string]any{
				"id": id.String(), "family_id": famID.String(), "user_agent": nullableText(ua), "ip_address": nullableText(ip),
				"expires_at": exp.UTC().Format(time.RFC3339Nano), "revoked_at": revAt, "created_at": created.UTC().Format(time.RFC3339Nano),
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

func (h *Handler) revokeUserSessions(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	targetID, err := httputil.ParseUUIDParam(r, "userId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		if _, sErr := tx.Exec(ctx, `SELECT increment_user_security_version($1::uuid)`, targetID); sErr != nil {
			return sErr
		}
		_, rErr := tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`, targetID)
		return rErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"status": "revoked"})
}

func (h *Handler) updateUserBatch(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	targetID, err := httputil.ParseUUIDParam(r, "userId")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		BatchID   string `json:"batch_id"`
		BatchIDCC string `json:"batchId"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	batchIDStr := strings.TrimSpace(body.BatchID)
	if batchIDStr == "" {
		batchIDStr = strings.TrimSpace(body.BatchIDCC)
	}
	bid, pErr := uuid.Parse(batchIDStr)
	if pErr != nil || bid == uuid.Nil {
		httputil.HandleError(w, httputil.BadRequest("valid batchId is required"))
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		_, uErr := tx.Exec(ctx, `
			INSERT INTO user_academic_profiles (id, user_id, batch_id, assignment_source, assigned_by, updated_at)
			VALUES (gen_random_uuid(), $1, $2, 'ADMIN_OVERRIDE', $3, now())
			ON CONFLICT (user_id) DO UPDATE SET batch_id = EXCLUDED.batch_id, assignment_source = 'ADMIN_OVERRIDE', assigned_by = EXCLUDED.assigned_by, updated_at = now()
		`, targetID, bid, uid)
		return uErr
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"user_id": targetID.String(), "batch_id": bid.String()})
}

func (h *Handler) listStudents(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	limit := httputil.ParseLimit(r, 50, 10000)
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	if search == "" {
		search = strings.TrimSpace(r.URL.Query().Get("search"))
	}
	statusFilter := strings.TrimSpace(r.URL.Query().Get("status"))
	ctx := r.Context()
	var items []map[string]any
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		q := `
			SELECT s.id, s.normalized_email, s.status::text, s.created_at,
				u.id, u.full_name, u.global_role::text,
				b.admission_year, b.graduation_year,
				p.name, p.code
			FROM authorized_students s
			LEFT JOIN users u ON LOWER(u.email) = s.normalized_email AND u.deleted_at IS NULL
			LEFT JOIN user_academic_profiles ap ON ap.user_id = u.id
			LEFT JOIN academic_batches b ON b.id = ap.batch_id
			LEFT JOIN academic_programs p ON p.id = b.program_id
			WHERE 1=1
		`
		args := []any{}
		idx := 1
		if statusFilter != "" && (statusFilter == "ACTIVE" || statusFilter == "REVOKED") {
			q += ` AND s.status::text = $` + strconv.Itoa(idx)
			args = append(args, statusFilter)
			idx++
		}
		if search != "" {
			q += ` AND (s.normalized_email ILIKE $` + strconv.Itoa(idx) + ` OR u.full_name ILIKE $` + strconv.Itoa(idx) + `)`
			args = append(args, "%"+search+"%")
			idx++
		}
		q += ` ORDER BY s.created_at DESC LIMIT $` + strconv.Itoa(idx)
		args = append(args, limit)
		rows, qErr := tx.Query(ctx, q, args...)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		items = make([]map[string]any, 0)
		for rows.Next() {
			var id uuid.UUID
			var email, status string
			var createdAt time.Time
			var uID pgtype.UUID
			var uName, uRole, progName, progCode pgtype.Text
			var admYear, gradYear pgtype.Int4
			if sErr := rows.Scan(&id, &email, &status, &createdAt,
				&uID, &uName, &uRole,
				&admYear, &gradYear,
				&progName, &progCode,
			); sErr != nil {
				return sErr
			}
			var userObj any
			if uID.Valid {
				var acadObj any
				if admYear.Valid && gradYear.Valid && progCode.Valid {
					acadObj = map[string]any{
						"batch": map[string]any{
							"admissionYear":  admYear.Int32,
							"graduationYear": gradYear.Int32,
							"program": map[string]any{
								"name": nullableText(progName),
								"code": nullableText(progCode),
							},
						},
					}
				}
				userObj = map[string]any{
					"id":              uuid.UUID(uID.Bytes).String(),
					"fullName":        nullableText(uName),
					"globalRole":      nullableText(uRole),
					"academicProfile": acadObj,
				}
			}
			items = append(items, map[string]any{
				"id":               id.String(),
				"normalizedEmail":  email,
				"normalized_email": email,
				"status":           status,
				"createdAt":        createdAt.UTC().Format(time.RFC3339Nano),
				"created_at":       createdAt.UTC().Format(time.RFC3339Nano),
				"user":             userObj,
			})
		}
		return rows.Err()
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"data":       items,
		"pagination": map[string]any{"next_cursor": nil},
	})
}

func (h *Handler) addStudent(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	var body struct {
		Email string `json:"email"`
	}
	if err := httputil.DecodeJSON(r, &body); err != nil {
		httputil.HandleError(w, err)
		return
	}
	email := strings.TrimSpace(strings.ToLower(body.Email))
	if !strings.Contains(email, "@") {
		httputil.HandleError(w, httputil.BadRequest("valid email is required"))
		return
	}
	ctx := r.Context()
	var id uuid.UUID
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		return tx.QueryRow(ctx, `
			INSERT INTO authorized_students (id, normalized_email, status, created_by, updated_by, updated_at)
			VALUES (gen_random_uuid(), $1, 'ACTIVE', $2, $2, now())
			RETURNING id
		`, email, uid).Scan(&id)
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"id": id.String(), "normalized_email": email, "status": "ACTIVE"})
}

func (h *Handler) importStudentsCSV(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 2*1024*1024)
	if err := r.ParseMultipartForm(2 * 1024 * 1024); err != nil {
		httputil.HandleError(w, httputil.BadRequest("invalid multipart upload (max 2MB)"))
		return
	}
	f, _, err := r.FormFile("file")
	if err != nil {
		httputil.HandleError(w, httputil.BadRequest("file field is required"))
		return
	}
	defer func() { _ = f.Close() }()

	cr := csv.NewReader(f)
	header, err := cr.Read()
	if err != nil {
		httputil.HandleError(w, httputil.BadRequest("invalid CSV header"))
		return
	}
	emailCol := -1
	for i, col := range header {
		c := strings.TrimPrefix(strings.TrimSpace(strings.ToLower(col)), "\ufeff")
		if c == "email" {
			emailCol = i
			break
		}
	}
	if emailCol < 0 {
		httputil.HandleError(w, httputil.BadRequest("CSV must contain an email column"))
		return
	}

	var emails []string
	for {
		rec, rErr := cr.Read()
		if errors.Is(rErr, io.EOF) {
			break
		}
		if rErr != nil {
			httputil.HandleError(w, httputil.BadRequest("malformed CSV row"))
			return
		}
		if len(emails) >= 5000 {
			httputil.HandleError(w, httputil.BadRequest("Maximum row limit of 5000 exceeded"))
			return
		}
		if emailCol < len(rec) {
			e := strings.TrimSpace(strings.ToLower(rec[emailCol]))
			if strings.Contains(e, "@") {
				emails = append(emails, e)
			}
		}
	}

	ctx := r.Context()
	var imported int64
	if len(emails) > 0 {
		err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
			if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
				return sErr
			}
			tag, iErr := tx.Exec(ctx, `
				INSERT INTO authorized_students (id, normalized_email, status, created_by, updated_by, updated_at)
				SELECT gen_random_uuid(), e, 'ACTIVE', $2, $2, now()
				FROM unnest($1::text[]) AS e
				ON CONFLICT (normalized_email) DO NOTHING
			`, emails, uid)
			if iErr != nil {
				return iErr
			}
			imported = tag.RowsAffected()
			return nil
		})
		if err != nil {
			httputil.HandleError(w, err)
			return
		}
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"imported": imported, "total_rows": len(emails)})
}

func (h *Handler) deleteStudent(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	sid, err := httputil.ParseUUIDParam(r, "id")
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	err = database.WithSystemTx(ctx, h.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", uid.String()); sErr != nil {
			return sErr
		}
		var deletedEmail string
		dErr := tx.QueryRow(ctx, `DELETE FROM authorized_students WHERE id = $1 RETURNING normalized_email`, sid).Scan(&deletedEmail)
		if errors.Is(dErr, pgx.ErrNoRows) {
			return httputil.NotFound("Authorized student not found")
		}
		if dErr != nil {
			return dErr
		}
		// L3: Invalidate active sessions and increment security_version for the removed student.
		var removedUID uuid.UUID
		if uErr := tx.QueryRow(ctx, `
			UPDATE users
			SET security_version = security_version + 1, updated_at = now()
			WHERE LOWER(email) = $1 AND deleted_at IS NULL
			RETURNING id
		`, strings.ToLower(strings.TrimSpace(deletedEmail))).Scan(&removedUID); uErr == nil {
			if _, rErr := tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`, removedUID); rErr != nil {
				return rErr
			}
		} else if !errors.Is(uErr, pgx.ErrNoRows) {
			return uErr
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func isValidGlobalRole(role string) bool {
	return role == "STUDENT" || role == "FACULTY_MENTOR" || role == "FACULTY_ADMIN" || role == "PLATFORM_ADMIN"
}
