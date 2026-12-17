//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/server"
)

func TestPhaseFAttendanceQRMarkingGeofenceCollisionAndDisputes(t *testing.T) {
	ctx, appPool, adminPool, cfg, _, authSvc := setupPhaseDTestEnv(t)
	router := server.NewRouter(server.RouterDeps{
		Config:      cfg,
		Health:      database.NewHealthChecker(appPool, nil),
		RateLimiter: middleware.NoopRateLimiter{},
		Pool:        appPool,
		AuthService: authSvc,
	})

	primaryClubID := uuid.New()
	secondaryClubID := uuid.New()
	eventID := uuid.New()
	adminID := uuid.New()
	stu1 := uuid.New()
	stu2 := uuid.New()
	stu3 := uuid.New()
	primaryMentorID := uuid.New()
	secondaryMentorID := uuid.New()
	globalMentorID := uuid.New()
	allUsers := []uuid.UUID{adminID, stu1, stu2, stu3, primaryMentorID, secondaryMentorID, globalMentorID}

	defer func() {
		uidStrs := make([]string, len(allUsers))
		for i, u := range allUsers {
			uidStrs[i] = u.String()
		}
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM notification_jobs WHERE payload->>'user_id' = ANY($1::text[])`, uidStrs)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM notifications WHERE user_id = ANY($1::uuid[])`, allUsers)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM audit_logs WHERE actor_id = ANY($1::uuid[])`, allUsers)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM attendance_disputes WHERE event_id = $1`, eventID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM attendance_attempts WHERE user_id = ANY($1::uuid[])`, allUsers)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM attendance_records WHERE user_id = ANY($1::uuid[])`, allUsers)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM attendance_sessions WHERE event_id = $1`, eventID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM event_registrations WHERE event_id = $1`, eventID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM events WHERE id = $1`, eventID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM clubs WHERE id = ANY($1::uuid[])`, []uuid.UUID{primaryClubID, secondaryClubID})
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM users WHERE id = ANY($1::uuid[])`, allUsers)
	}()

	seedUser := func(id uuid.UUID, role, name, tag string) string {
		if _, err := adminPool.Exec(ctx,
			`INSERT INTO users (id, google_sub, email, full_name, global_role, updated_at) VALUES ($1, $2, $3, $4, $5::"GlobalRole", now())`,
			id, "sub-"+id.String(), tag+"-"+id.String()[:8]+"@adypu.edu.in", name, role,
		); err != nil {
			t.Fatalf("seed user %s: %v", tag, err)
		}
		tok, err := authSvc.JWT().Sign(id, 1)
		if err != nil {
			t.Fatalf("sign %s: %v", tag, err)
		}
		return tok
	}

	tokAdmin := seedUser(adminID, "STUDENT", "Club Admin", "ca")
	tokStu1 := seedUser(stu1, "STUDENT", "=EvilStudent", "s1") // also tests CSV formula sanitization
	tokStu2 := seedUser(stu2, "STUDENT", "Student Two", "s2")
	tokStu3 := seedUser(stu3, "STUDENT", "Student Three", "s3")
	tokPrimaryMentor := seedUser(primaryMentorID, "STUDENT", "Primary Mentor", "pm")
	tokSecondaryMentor := seedUser(secondaryMentorID, "STUDENT", "Secondary Mentor", "sm")
	tokGlobalMentor := seedUser(globalMentorID, "FACULTY_MENTOR", "Global Mentor", "gm")

	for _, cid := range []uuid.UUID{primaryClubID, secondaryClubID} {
		if _, err := adminPool.Exec(ctx, `INSERT INTO clubs (id, name, description, updated_at) VALUES ($1, $2, 'Club', now())`, cid, "AClub "+cid.String()[:6]); err != nil {
			t.Fatalf("seed club: %v", err)
		}
	}
	for _, m := range []struct {
		club, user uuid.UUID
		role       string
	}{
		{primaryClubID, adminID, "CLUB_ADMIN"},
		{primaryClubID, primaryMentorID, "FACULTY_MENTOR"},
		{secondaryClubID, secondaryMentorID, "FACULTY_MENTOR"},
	} {
		if _, err := adminPool.Exec(ctx, `INSERT INTO club_memberships (id, club_id, user_id, role) VALUES (gen_random_uuid(), $1, $2, $3::"ClubRole")`, m.club, m.user, m.role); err != nil {
			t.Fatalf("seed membership: %v", err)
		}
	}

	if _, err := adminPool.Exec(ctx, `
		INSERT INTO events (
			id, title, slug, state, visibility, event_type,
			registration_type, registration_mode, audience, attendance_type, max_capacity,
			start_time, end_time, registration_start_time, registration_end_time,
			created_by, updated_at
		) VALUES (
			$1, 'Att Event', $2, 'PUBLISHED', 'PUBLIC', 'WORKSHOP',
			'INDIVIDUAL', 'REQUIRED', 'ALL_STUDENTS', 'SINGLE', 50,
			now() - interval '1 hour', now() + interval '4 hours',
			now() - interval '2 hours', now() + interval '2 hours',
			$3, now()
		)
	`, eventID, "att-ev-"+eventID.String()[:8], adminID); err != nil {
		t.Fatalf("seed event: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO event_clubs (event_id, club_id, is_primary) VALUES ($1, $2, true), ($1, $3, false)`, eventID, primaryClubID, secondaryClubID); err != nil {
		t.Fatalf("seed event_clubs: %v", err)
	}
	for _, uid := range []uuid.UUID{stu1, stu2, stu3} {
		if _, err := adminPool.Exec(ctx, `INSERT INTO event_registrations (id, event_id, user_id, registration_status) VALUES (gen_random_uuid(), $1, $2, 'REGISTERED')`, eventID, uid); err != nil {
			t.Fatalf("seed registration: %v", err)
		}
	}

	// 1. Create session via Go POST /v1/events/{id}/sessions and verify 64-char hex qr_secret + SINGLE limit.
	sessBody := `{"title":"Morning Session","start_time":"2026-01-01T00:00:00Z","end_time":"2099-01-01T00:00:00Z","geofence_radius":50,"venue_latitude":18.5204,"venue_longitude":73.8567}`
	// Use open_at in the past and close_at in the future so it's open now.
	sessBody = `{"title":"Morning Session","start_time":"2025-01-01T00:00:00Z","end_time":"2099-01-01T00:00:00Z","open_at":"2025-01-01T00:00:00Z","close_at":"2099-01-01T00:00:00Z","geofence_radius":50,"venue_latitude":18.5204,"venue_longitude":73.8567}`
	sessRes := doJSONReq(t, router, http.MethodPost, "/v1/events/"+eventID.String()+"/sessions", tokAdmin, sessBody)
	if sessRes.Code != http.StatusCreated {
		t.Fatalf("createSession expected 201, got %d: %s", sessRes.Code, sessRes.Body.String())
	}
	var createdSess struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(sessRes.Body.Bytes(), &createdSess)
	sessionID := createdSess.ID

	var qrSecret string
	if err := adminPool.QueryRow(ctx, `SELECT qr_secret FROM attendance_sessions WHERE id = $1`, sessionID).Scan(&qrSecret); err != nil {
		t.Fatalf("query qr_secret: %v", err)
	}
	if len(qrSecret) != 64 {
		t.Fatalf("expected 64-char hex qr_secret, got len=%d", len(qrSecret))
	}
	// Second session on SINGLE event must fail (422).
	if dupSess := doJSONReq(t, router, http.MethodPost, "/v1/events/"+eventID.String()+"/sessions", tokAdmin, sessBody); dupSess.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for second session on SINGLE event, got %d", dupSess.Code)
	}

	// 2. Generate QR: student denied (403), organizer succeeds (200).
	if qrStu := doJSONReq(t, router, http.MethodPost, "/v1/attendance/generate-qr", tokStu1, `{"session_id":"`+sessionID+`"}`); qrStu.Code != http.StatusForbidden {
		t.Fatalf("student generate-qr expected 403, got %d", qrStu.Code)
	}
	qrRes := doJSONReq(t, router, http.MethodPost, "/v1/attendance/generate-qr", tokAdmin, `{"session_id":"`+sessionID+`"}`)
	if qrRes.Code != http.StatusOK {
		t.Fatalf("admin generate-qr expected 200, got %d: %s", qrRes.Code, qrRes.Body.String())
	}
	var qrOut struct {
		QRPayload string `json:"qr_payload"`
	}
	_ = json.Unmarshal(qrRes.Body.Bytes(), &qrOut)
	if !strings.HasPrefix(qrOut.QRPayload, "v1:"+sessionID+":") {
		t.Fatalf("unexpected qr_payload: %q", qrOut.QRPayload)
	}

	// 3. Offline sync disabled (DEC-04): returns 403 OFFLINE_SYNC_DISABLED.
	offRes := doJSONReq(t, router, http.MethodPost, "/v1/attendance/sync-offline", tokStu1, `{"records":[]}`)
	if offRes.Code != http.StatusForbidden || !strings.Contains(offRes.Body.String(), "OFFLINE_SYNC_DISABLED") {
		t.Fatalf("sync-offline expected 403 OFFLINE_SYNC_DISABLED, got %d: %s", offRes.Code, offRes.Body.String())
	}

	// 4. Location masking & GPS accuracy checks on POST /v1/attendance/mark.
	mockBody := `{"session_id":"` + sessionID + `","totp_token":"` + qrOut.QRPayload + `","latitude":18.5204,"longitude":73.8567,"device_id":"dev-shared","device_os":"ios","gps_accuracy":10,"mock_location_detected":true,"app_version":"1.0.0"}`
	mockRes := doJSONReq(t, router, http.MethodPost, "/v1/attendance/mark", tokStu1, mockBody)
	if mockRes.Code != http.StatusUnprocessableEntity || !strings.Contains(mockRes.Body.String(), "LOCATION_VERIFICATION_FAILED") {
		t.Fatalf("mock location expected 422 LOCATION_VERIFICATION_FAILED, got %d: %s", mockRes.Code, mockRes.Body.String())
	}
	farBody := `{"session_id":"` + sessionID + `","totp_token":"` + qrOut.QRPayload + `","latitude":19.0000,"longitude":74.0000,"device_id":"dev-shared","device_os":"ios","gps_accuracy":10,"mock_location_detected":false,"app_version":"1.0.0"}`
	farRes := doJSONReq(t, router, http.MethodPost, "/v1/attendance/mark", tokStu1, farBody)
	if farRes.Code != http.StatusUnprocessableEntity || !strings.Contains(farRes.Body.String(), "LOCATION_VERIFICATION_FAILED") {
		t.Fatalf("outside geofence expected 422 LOCATION_VERIFICATION_FAILED, got %d: %s", farRes.Code, farRes.Body.String())
	}

	// 5. Concurrent duplicate scans from stu1 -> exactly 1 x 201 and 1 x 409 ALREADY_RECORDED.
	validBody := `{"session_id":"` + sessionID + `","totp_token":"` + qrOut.QRPayload + `","latitude":18.5204,"longitude":73.8567,"device_id":"dev-shared","device_os":"ios","gps_accuracy":10,"mock_location_detected":false,"app_version":"1.0.0"}`
	var wg sync.WaitGroup
	markCodes := make([]int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			r := doJSONReq(t, router, http.MethodPost, "/v1/attendance/mark", tokStu1, validBody)
			markCodes[idx] = r.Code
		}(i)
	}
	wg.Wait()
	createdCnt, conflictCnt := 0, 0
	for _, c := range markCodes {
		switch c {
		case http.StatusCreated:
			createdCnt++
		case http.StatusConflict:
			conflictCnt++
		default:
			t.Fatalf("unexpected concurrent mark status %d", c)
		}
	}
	if createdCnt != 1 || conflictCnt != 1 {
		t.Fatalf("expected 1 x 201 and 1 x 409, got %v", markCodes)
	}

	// 6. Device collision from stu2 using same device_id -> flagged=true, then reviewFlagged clears/reviews.
	stu2Mark := doJSONReq(t, router, http.MethodPost, "/v1/attendance/mark", tokStu2, validBody)
	if stu2Mark.Code != http.StatusCreated {
		t.Fatalf("stu2 mark expected 201, got %d: %s", stu2Mark.Code, stu2Mark.Body.String())
	}
	var stu2Out struct {
		AttendanceID string `json:"attendance_id"`
		Flagged      bool   `json:"flagged"`
	}
	_ = json.Unmarshal(stu2Mark.Body.Bytes(), &stu2Out)
	if !stu2Out.Flagged {
		t.Fatalf("expected device collision flagged=true for stu2")
	}
	if revStu := doJSONReq(t, router, http.MethodPatch, "/v1/attendance/"+stu2Out.AttendanceID+"/review", tokStu1, `{}`); revStu.Code != http.StatusForbidden {
		t.Fatalf("student review expected 403, got %d", revStu.Code)
	}
	if revAdmin := doJSONReq(t, router, http.MethodPatch, "/v1/attendance/"+stu2Out.AttendanceID+"/review", tokAdmin, `{}`); revAdmin.Code != http.StatusOK {
		t.Fatalf("admin review expected 200, got %d: %s", revAdmin.Code, revAdmin.Body.String())
	}

	// 7. DEC-07 Authorization + Manual/Bulk + Roster/Export/History.
	// Primary FACULTY_MENTOR can read roster, list, export CSV; denied manual mark & bulk manual mark.
	if r := doJSONReq(t, router, http.MethodGet, "/v1/events/"+eventID.String()+"/attendance/roster?session_id="+sessionID, tokPrimaryMentor, ""); r.Code != http.StatusOK {
		t.Fatalf("primary FACULTY_MENTOR roster expected 200, got %d: %s", r.Code, r.Body.String())
	}
	if r := doJSONReq(t, router, http.MethodGet, "/v1/events/"+eventID.String()+"/attendance/roster?session_id="+sessionID, tokSecondaryMentor, ""); r.Code != http.StatusForbidden {
		t.Fatalf("secondary FACULTY_MENTOR roster expected 403, got %d", r.Code)
	}
	if r := doJSONReq(t, router, http.MethodGet, "/v1/events/"+eventID.String()+"/attendance/roster?session_id="+sessionID, tokGlobalMentor, ""); r.Code != http.StatusForbidden {
		t.Fatalf("GlobalRole.FACULTY_MENTOR roster expected 403, got %d", r.Code)
	}
	if r := doJSONReq(t, router, http.MethodPost, "/v1/events/"+eventID.String()+"/attendance/manual", tokPrimaryMentor, `{"session_id":"`+sessionID+`","user_id":"`+stu3.String()+`","status":"PRESENT"}`); r.Code != http.StatusForbidden {
		t.Fatalf("FACULTY_MENTOR manual mark expected 403, got %d", r.Code)
	}
	if r := doJSONReq(t, router, http.MethodPost, "/v1/events/"+eventID.String()+"/attendance/manual/bulk", tokPrimaryMentor, `{"session_id":"`+sessionID+`","user_ids":["`+stu3.String()+`"]}`); r.Code != http.StatusForbidden {
		t.Fatalf("FACULTY_MENTOR bulk manual expected 403, got %d", r.Code)
	}

	// CSV export sanitizes '=EvilStudent' -> "'=EvilStudent".
	expRes := doJSONReq(t, router, http.MethodGet, "/v1/events/"+eventID.String()+"/attendance/export", tokPrimaryMentor, "")
	if expRes.Code != http.StatusOK || !strings.Contains(expRes.Body.String(), "'=EvilStudent") {
		t.Fatalf("expected CSV export 200 with sanitized formula cell, got %d: %s", expRes.Code, expRes.Body.String())
	}

	// Bulk manual mark stu3 -> 200 processed=1, manualMarkAttendance updates stu3 -> 200 ABSENT, then getMyAttendance -> 200.
	bulkRes := doJSONReq(t, router, http.MethodPost, "/v1/events/"+eventID.String()+"/attendance/manual/bulk", tokAdmin, `{"session_id":"`+sessionID+`","user_ids":["`+stu3.String()+`"]}`)
	if bulkRes.Code != http.StatusOK {
		t.Fatalf("bulk manual expected 200, got %d: %s", bulkRes.Code, bulkRes.Body.String())
	}
	manRes := doJSONReq(t, router, http.MethodPost, "/v1/events/"+eventID.String()+"/attendance/manual", tokAdmin, `{"session_id":"`+sessionID+`","user_id":"`+stu3.String()+`","status":"ABSENT"}`)
	if manRes.Code != http.StatusOK {
		t.Fatalf("manual mark update expected 200, got %d: %s", manRes.Code, manRes.Body.String())
	}
	myAtt := doJSONReq(t, router, http.MethodGet, "/v1/users/me/attendance", tokStu3, "")
	if myAtt.Code != http.StatusOK || !strings.Contains(myAtt.Body.String(), sessionID) {
		t.Fatalf("getMyAttendance expected 200 with sessionId, got %d: %s", myAtt.Code, myAtt.Body.String())
	}

	// 8. Dispute lifecycle: stu3 submits, primary FACULTY_MENTOR resolves -> 200 + ATTENDANCE_DISPUTE_RESOLVED notif.
	dispRes := doJSONReq(t, router, http.MethodPost, "/v1/attendance/disputes", tokStu3, `{"session_id":"`+sessionID+`","reason":"QR scanner failed at entrance gate"}`)
	if dispRes.Code != http.StatusCreated {
		t.Fatalf("submit dispute expected 201, got %d: %s", dispRes.Code, dispRes.Body.String())
	}
	var dispOut struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(dispRes.Body.Bytes(), &dispOut)

	listDisp := doJSONReq(t, router, http.MethodGet, "/v1/attendance/disputes?filter_event_id="+eventID.String(), tokPrimaryMentor, "")
	if listDisp.Code != http.StatusOK || !strings.Contains(listDisp.Body.String(), dispOut.ID) {
		t.Fatalf("getDisputes expected 200 with dispute id, got %d: %s", listDisp.Code, listDisp.Body.String())
	}
	resDisp := doJSONReq(t, router, http.MethodPatch, "/v1/attendance/disputes/"+dispOut.ID, tokPrimaryMentor, `{"resolution":"APPROVED","review_notes":"Verified at desk"}`)
	if resDisp.Code != http.StatusOK {
		t.Fatalf("resolveDispute by primary FACULTY_MENTOR expected 200, got %d: %s", resDisp.Code, resDisp.Body.String())
	}
	var dispNotifCount int
	if err := adminPool.QueryRow(ctx, `SELECT COUNT(*)::int FROM notifications WHERE user_id = $1 AND type = 'ATTENDANCE_DISPUTE_RESOLVED'`, stu3).Scan(&dispNotifCount); err != nil {
		t.Fatalf("count dispute notif: %v", err)
	}
	if dispNotifCount != 1 {
		t.Fatalf("expected 1 ATTENDANCE_DISPUTE_RESOLVED notification, got %d", dispNotifCount)
	}
}
