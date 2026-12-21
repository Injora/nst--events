//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/server"
)

func doJSONReq(t *testing.T, h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	var bodyReader *strings.Reader
	if body != "" {
		bodyReader = strings.NewReader(body)
	} else {
		bodyReader = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, bodyReader)
	req.Header.Set("X-App-Version", "1.0.0")
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestPhaseEBusinessDomainsAndRLSEndToEnd(t *testing.T) {
	ctx, appPool, adminPool, cfg, _, authSvc := setupPhaseDTestEnv(t)

	platformAdmin := uuid.New()
	facultyAdmin := uuid.New()
	globalMentor := uuid.New()
	clubAdmin := uuid.New()
	clubMentor := uuid.New()
	studentA := uuid.New()
	studentB := uuid.New()
	progID := uuid.New()
	batchID := uuid.New()
	notifA := uuid.New()
	policySlug := "privacy-e-" + uuid.New().String()[:6]

	t.Cleanup(func() {
		cleanCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if _, err := adminPool.Exec(cleanCtx, `DELETE FROM notification_preferences WHERE user_id = $1`, studentA); err != nil {
			t.Errorf("clean up notification preferences: %v", err)
		}
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM notifications WHERE user_id IN ($1, $2, $3)`, studentA, studentB, clubAdmin)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM notification_jobs WHERE payload->>'user_id' IN ($1, $2, $3)`, studentA.String(), studentB.String(), clubAdmin.String())
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM push_tokens WHERE user_id = $1`, studentA)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM project_likes WHERE user_id IN ($1, $2)`, studentA, studentB)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM projects WHERE owner_id IN ($1, $2)`, studentA, studentB)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM student_profiles WHERE user_id IN ($1, $2)`, studentA, studentB)
		if _, err := adminPool.Exec(cleanCtx, `DELETE FROM attendance_records WHERE user_id=$1`, studentA); err != nil {
			t.Error(err)
		}
		if _, err := adminPool.Exec(cleanCtx, `DELETE FROM attendance_sessions WHERE created_by=$1`, clubAdmin); err != nil {
			t.Error(err)
		}
		for _, query := range []string{
			`DELETE FROM event_registration_responses WHERE event_registration_id IN (SELECT id FROM event_registrations WHERE user_id=$1)`,
			`DELETE FROM event_registrations WHERE user_id=$1`,
			`DELETE FROM teams WHERE leader_id=$1`,
		} {
			if _, err := adminPool.Exec(cleanCtx, query, studentA); err != nil {
				t.Error(err)
			}
		}
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM event_result_sets WHERE event_id IN (SELECT id FROM events WHERE created_by = $1)`, clubAdmin)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM event_forms WHERE event_id IN (SELECT id FROM events WHERE created_by = $1)`, clubAdmin)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM attendance_sessions WHERE event_id IN (SELECT id FROM events WHERE created_by = $1)`, clubAdmin)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM event_clubs WHERE event_id IN (SELECT id FROM events WHERE created_by = $1)`, clubAdmin)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM events WHERE created_by = $1`, clubAdmin)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM club_memberships WHERE user_id IN ($1, $2, $3, $4)`, clubAdmin, clubMentor, studentA, studentB)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM clubs WHERE id NOT IN (SELECT club_id FROM club_memberships)`)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM field_definitions WHERE key LIKE 'phase_e_%'`)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM audit_logs WHERE actor_id = $1`, platformAdmin)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM system_policies WHERE slug = $1`, policySlug)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM authorized_students WHERE normalized_email LIKE 'csv_%@adypu.edu.in'`)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM user_academic_profiles WHERE user_id IN ($1, $2)`, studentA, studentB)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM academic_batches WHERE id = $1`, batchID)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM academic_programs WHERE id = $1`, progID)
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM users WHERE id IN ($1,$2,$3,$4,$5,$6,$7)`,
			platformAdmin, facultyAdmin, globalMentor, clubAdmin, clubMentor, studentA, studentB)
	})

	seedUser := func(id uuid.UUID, role, tag string) string {
		_, err := adminPool.Exec(ctx,
			`INSERT INTO users (id, google_sub, email, full_name, global_role, updated_at) VALUES ($1, $2, $3, $4, $5::"GlobalRole", now())`,
			id, "sub-"+id.String(), tag+"-"+id.String()[:8]+"@adypu.edu.in", "User "+tag, role,
		)
		if err != nil {
			t.Fatalf("seed user %s: %v", tag, err)
		}
		tok, err := authSvc.JWT().Sign(id, 1)
		if err != nil {
			t.Fatalf("sign %s: %v", tag, err)
		}
		return tok
	}

	tokPlatform := seedUser(platformAdmin, "PLATFORM_ADMIN", "pa")
	tokFaculty := seedUser(facultyAdmin, "FACULTY_ADMIN", "fa")
	tokGlobalMentor := seedUser(globalMentor, "FACULTY_MENTOR", "gm")
	tokClubAdmin := seedUser(clubAdmin, "STUDENT", "ca")
	tokClubMentor := seedUser(clubMentor, "FACULTY_MENTOR", "cm")
	tokStudentA := seedUser(studentA, "STUDENT", "sa")
	tokStudentB := seedUser(studentB, "STUDENT", "sb")

	// Seed academic program/batch + student profile + policy + notification
	if _, err := adminPool.Exec(ctx, `INSERT INTO academic_programs (id, name, code, updated_at) VALUES ($1, 'BTech E', $2, now())`, progID, "BTECH-"+progID.String()[:4]); err != nil {
		t.Fatalf("seed program: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO academic_batches (id, program_id, admission_year, graduation_year, updated_at) VALUES ($1, $2, 2025, 2029, now())`, batchID, progID); err != nil {
		t.Fatalf("seed batch: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO student_profiles (user_id, slug, headline, directory_listed) VALUES ($1, $2, 'Builder', true) ON CONFLICT (user_id) DO UPDATE SET slug = EXCLUDED.slug, headline = EXCLUDED.headline, directory_listed = EXCLUDED.directory_listed`, studentA, "stu-a-"+studentA.String()[:6]); err != nil {
		t.Fatalf("seed student_profile: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO system_policies (slug, title, published_content, draft_content, concurrency_revision, published_version) VALUES ($1, 'Privacy', 'Pub v1', 'Draft v1', 1, 1)`, policySlug); err != nil {
		t.Fatalf("seed policy: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO notifications (id, user_id, title, body, type, idempotency_key) VALUES ($1, $2, 'Hi', 'Body', 'EVENT_REMINDER', $3)`, notifA, studentA, "idem-"+notifA.String()); err != nil {
		t.Fatalf("seed notification: %v", err)
	}

	router := server.NewRouter(server.RouterDeps{
		Config:      cfg,
		Health:      database.NewHealthChecker(appPool, nil),
		RateLimiter: middleware.NoopRateLimiter{},
		Pool:        appPool,
		AuthService: authSvc,
	})

	// 1. Users (/users/* and /v1/users/*)
	for _, p := range []string{"/users/me", "/v1/users/me"} {
		if rec := doJSONReq(t, router, http.MethodGet, p, tokStudentA, ""); rec.Code != 200 {
			t.Fatalf("GET %s: got %d (%s)", p, rec.Code, rec.Body.String())
		}
	}
	if rec := doJSONReq(t, router, http.MethodPatch, "/v1/users/me", tokStudentA, `{"full_name":"Updated A"}`); rec.Code != 200 {
		t.Fatalf("PATCH /v1/users/me: got %d (%s)", rec.Code, rec.Body.String())
	}
	if rec := doJSONReq(t, router, http.MethodPost, "/v1/users/me/push-token", tokStudentA, `{"device_id":"dev-1","expo_token":"ExponentPushToken[123]","platform":"ios"}`); rec.Code != 200 {
		t.Fatalf("POST push-token: got %d (%s)", rec.Code, rec.Body.String())
	}

	// 2. Policies (public + admin optimistic concurrency)
	if rec := doJSONReq(t, router, http.MethodGet, "/v1/policies/"+policySlug, "", ""); rec.Code != 200 {
		t.Fatalf("GET public policy: got %d (%s)", rec.Code, rec.Body.String())
	}
	if rec := doJSONReq(t, router, http.MethodGet, "/v1/admin/policies/"+policySlug, tokFaculty, ""); rec.Code != 403 {
		t.Fatalf("GET admin policy as FACULTY_ADMIN: got %d want 403", rec.Code)
	}
	if rec := doJSONReq(t, router, http.MethodPut, "/v1/admin/policies/"+policySlug, tokPlatform, `{"action":"SAVE_DRAFT","content":"Draft v2","base_concurrency_revision":1}`); rec.Code != 200 {
		t.Fatalf("PUT admin policy SAVE_DRAFT: got %d (%s)", rec.Code, rec.Body.String())
	}
	if rec := doJSONReq(t, router, http.MethodPut, "/v1/admin/policies/"+policySlug, tokPlatform, `{"action":"SAVE_DRAFT","content":"Stale","base_concurrency_revision":1}`); rec.Code != 409 {
		t.Fatalf("PUT admin policy stale revision: got %d want 409", rec.Code)
	}

	codes := make(chan int, 2)
	for range 2 {
		go func() {
			codes <- doJSONReq(t, router, http.MethodPut, "/v1/admin/policies/"+policySlug, tokPlatform, `{"action":"SAVE_DRAFT","content":"Concurrent","base_concurrency_revision":2}`).Code
		}()
	}
	first, second := <-codes, <-codes
	if !(first == 200 && second == 409 || first == 409 && second == 200) {
		t.Fatalf("concurrent policy writes returned %d and %d", first, second)
	}

	// 3. Notifications (cross-user RLS isolation) & Dashboard
	if rec := doJSONReq(t, router, http.MethodGet, "/v1/notifications/unread-count", tokStudentA, ""); rec.Code != 200 {
		t.Fatalf("GET unread-count: got %d", rec.Code)
	}
	if rec := doJSONReq(t, router, http.MethodPatch, "/v1/notifications/"+notifA.String()+"/read", tokStudentB, ""); rec.Code != 404 {
		t.Fatalf("cross-user mark read: got %d want 404", rec.Code)
	}
	if rec := doJSONReq(t, router, http.MethodPatch, "/v1/notifications/"+notifA.String()+"/read", tokStudentA, ""); rec.Code != 200 {
		t.Fatalf("owner mark read: got %d (%s)", rec.Code, rec.Body.String())
	}
	if rec := doJSONReq(t, router, http.MethodGet, "/v1/dashboard/summary", tokStudentA, ""); rec.Code != 200 {
		t.Fatalf("GET dashboard summary: got %d (%s)", rec.Code, rec.Body.String())
	}

	// 4. Clubs & DEC-07 membership/oversight boundaries
	clubRec := doJSONReq(t, router, http.MethodPost, "/clubs", tokPlatform, `{"name":"PhaseE Club `+uuid.New().String()[:6]+`","initial_admin_id":"`+clubAdmin.String()+`"}`)
	if clubRec.Code != 201 {
		t.Fatalf("POST /clubs: got %d (%s)", clubRec.Code, clubRec.Body.String())
	}
	var clubCreated struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(clubRec.Body).Decode(&clubCreated)

	// Re-sign clubAdmin token because createClub increments security_version
	tokClubAdmin, _ = authSvc.JWT().Sign(clubAdmin, 2)

	if rec := doJSONReq(t, router, http.MethodPost, "/clubs/"+clubCreated.ID+"/members", tokFaculty, `{"user_id":"`+clubMentor.String()+`","role":"FACULTY_MENTOR"}`); rec.Code != 201 {
		t.Fatalf("add FACULTY_MENTOR member: got %d (%s)", rec.Code, rec.Body.String())
	}
	tokClubMentor, _ = authSvc.JWT().Sign(clubMentor, 2)

	if rec := doJSONReq(t, router, http.MethodGet, "/clubs/"+clubCreated.ID+"/analytics", tokClubMentor, ""); rec.Code != 200 {
		t.Fatalf("club FACULTY_MENTOR analytics: got %d (%s)", rec.Code, rec.Body.String())
	}
	if rec := doJSONReq(t, router, http.MethodGet, "/clubs/"+clubCreated.ID+"/analytics", tokGlobalMentor, ""); rec.Code != 403 {
		t.Fatalf("global FACULTY_MENTOR unrelated club analytics: got %d want 403", rec.Code)
	}
	if rec := doJSONReq(t, router, http.MethodPost, "/clubs/"+clubCreated.ID+"/members", tokFaculty, `{"user_id":"`+studentA.String()+`","role":"MEMBER"}`); rec.Code != 403 {
		t.Fatalf("FACULTY_ADMIN add member: got %d want 403", rec.Code)
	}

	check := func(method, path, token, body string, want int) string {
		t.Helper()
		res := doJSONReq(t, router, method, path, token, body)
		if res.Code != want {
			t.Fatalf("%s %s: %d %s", method, path, res.Code, res.Body.String())
		}
		return res.Body.String()
	}
	// 5. Academics & Field Definitions
	if rec := doJSONReq(t, router, http.MethodGet, "/v1/academic-batches", tokGlobalMentor, ""); rec.Code != 403 {
		t.Fatalf("global FACULTY_MENTOR academic-batches: got %d want 403", rec.Code)
	}
	if rec := doJSONReq(t, router, http.MethodGet, "/v1/academic-batches", tokClubAdmin, ""); rec.Code != 200 || !strings.HasPrefix(rec.Body.String(), "[") || !strings.Contains(rec.Body.String(), `"display_name"`) {
		t.Fatalf("CLUB_ADMIN academic-batches: got %d (%s)", rec.Code, rec.Body.String())
	}
	if rec := doJSONReq(t, router, http.MethodPost, "/v1/field-definitions", tokClubAdmin, `{"key":"phase_e_`+uuid.New().String()[:6]+`","label":"GitHub","fieldType":"TEXT"}`); rec.Code != 201 {
		t.Fatalf("CLUB_ADMIN create field-definition: got %d (%s)", rec.Code, rec.Body.String())
	}

	// 6. Events, Event Forms, Event Results
	evRec := doJSONReq(t, router, http.MethodPost, "/v1/events", tokClubAdmin, `{"title":"Go Conf","visibility":"PUBLIC","start_time":"2026-12-20T10:00:00Z","end_time":"2026-12-20T12:00:00Z","registration_start_time":"2026-12-17T00:00:00Z","registration_end_time":"2026-12-20T09:00:00Z","club_ids":[{"club_id":"`+clubCreated.ID+`","is_primary":true}]}`)
	if evRec.Code != 201 {
		t.Fatalf("POST /v1/events: got %d (%s)", evRec.Code, evRec.Body.String())
	}
	var evCreated struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(evRec.Body).Decode(&evCreated); err != nil {
		t.Fatal(err)
	}
	eventPath := "/v1/events/" + evCreated.ID
	eventSlug := "audit-" + evCreated.ID
	check("PATCH", eventPath, tokClubAdmin, `{"slug":"`+eventSlug+`","end_time":"2026-12-20T14:00:00Z","metadata":{"banner_url":"demo"},"attendance_type":"MULTI_SESSION","audience":"SPECIFIC_BATCHES","audience_batch_ids":["`+batchID.String()+`"]}`, 200)
	eventDoc := check("GET", eventPath, tokClubAdmin, "", 200)
	for _, key := range []string{"14:00:00", "banner_url", "MULTI_SESSION", batchID.String(), eventSlug} {
		if !strings.Contains(eventDoc, key) {
			t.Fatal(eventDoc)
		}
	}
	check("PATCH", eventPath, tokClubAdmin, `{"audience":"ALL_STUDENTS"}`, 200)
	check("GET", "/v1/events?cursor=bad", tokClubAdmin, "", 400)
	check("GET", "/v1/admin/analytics/attendance", tokPlatform, "", 400)
	check("GET", "/v1/admin/analytics/attendance?start=2026-02-01T00:00:00Z&end=2026-01-01T00:00:00Z", tokPlatform, "", 400)

	if rec := doJSONReq(t, router, http.MethodPost, "/v1/events/"+evCreated.ID+"/submit-for-approval", tokClubAdmin, `{}`); rec.Code != 200 {
		t.Fatalf("submit-for-approval: got %d (%s)", rec.Code, rec.Body.String())
	}
	check("POST", eventPath+"/reject", tokClubMentor, `{"rejection_reason":`, 400)
	check("POST", eventPath+"/reject", tokClubMentor, `{"rejection_reason":"no"}`, 400)
	check("POST", eventPath+"/reject", tokClubMentor, `{"rejection_reason":"Please revise the location"}`, 200)
	check("POST", eventPath+"/submit-for-approval", tokClubAdmin, "{}", 200)
	if rec := doJSONReq(t, router, http.MethodPost, "/v1/events/"+evCreated.ID+"/approve", tokClubAdmin, `{}`); rec.Code != 403 {
		t.Fatalf("CLUB_ADMIN approve: got %d want 403", rec.Code)
	}
	if rec := doJSONReq(t, router, http.MethodPost, "/v1/events/"+evCreated.ID+"/approve", tokClubMentor, `{}`); rec.Code != 200 {
		t.Fatalf("ClubRole.FACULTY_MENTOR approve: got %d (%s)", rec.Code, rec.Body.String())
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO teams(id,event_id,name,normalized_name,leader_id) SELECT gen_random_uuid(),$1,'Team '||n,'team '||n,$2 FROM generate_series(1,51) n`, evCreated.ID, studentA); err != nil {
		t.Fatal(err)
	}
	type teamPage struct {
		Data       []struct{ ID string }
		Pagination struct{ NextCursor string }
	}
	var one, two teamPage
	if err := json.Unmarshal([]byte(check("GET", eventPath+"/teams", tokClubAdmin, "", 200)), &one); err != nil || len(one.Data) != 50 || one.Pagination.NextCursor != one.Data[49].ID {
		t.Fatalf("bad first team page %d %v", len(one.Data), err)
	}
	if err := json.Unmarshal([]byte(check("GET", eventPath+"/teams?cursor="+one.Pagination.NextCursor, tokClubAdmin, "", 200)), &two); err != nil || len(two.Data) != 1 || two.Data[0].ID == one.Pagination.NextCursor {
		t.Fatalf("bad next team page %d %v", len(two.Data), err)
	}
	var form struct{ ID string }
	if err := json.Unmarshal([]byte(check("POST", eventPath+"/forms", tokClubAdmin, `{"title":"Feedback"}`, 201)), &form); err != nil {
		t.Fatal(err)
	}
	formPath := eventPath + "/forms/" + form.ID
	check("PATCH", formPath+"/fields", tokClubAdmin, `{"fields":[{"definition":{"key":"phase_e_`+uuid.NewString()+`","label":"Feedback","fieldType":"TEXT"},"order":2,"isRequired":true}]}`, 200)
	check("PATCH", formPath+"/fields", tokClubAdmin, `{}`, 400)
	var doc struct {
		Fields []struct {
			FieldDefinitionID string
			Order             int
			IsRequired        bool
		}
	}
	if err := json.Unmarshal([]byte(check("GET", formPath, tokClubAdmin, "", 200)), &doc); err != nil || len(doc.Fields) != 1 || doc.Fields[0].Order != 2 || !doc.Fields[0].IsRequired {
		t.Fatalf("form fields: %+v %v", doc, err)
	}
	check("POST", formPath+"/publish", tokClubAdmin, "{}", 200)
	if _, err := adminPool.Exec(ctx, `INSERT INTO event_registrations(id,event_id,user_id) VALUES(gen_random_uuid(),$1,$2)`, evCreated.ID, studentA); err != nil {
		t.Fatal(err)
	}
	if _, err := adminPool.Exec(ctx, `WITH sessions AS (
      INSERT INTO attendance_sessions(id,event_id,title,start_time,end_time,open_at,close_at,qr_secret,created_by)
      SELECT gen_random_uuid(),$1,'Session '||n, now(),now()+interval '1 hour',now(),now()+interval '1 hour','fixture',$2 FROM generate_series(1,2)n RETURNING id)
      INSERT INTO attendance_records(session_id,user_id,status,method,marked_by)
      SELECT id,$3,'PRESENT','MANUAL',$2 FROM sessions`, evCreated.ID, clubAdmin, studentA); err != nil {
		t.Fatal(err)
	}
	var coverage struct {
		Rate  int `json:"attendance_rate"`
		Count int `json:"total_attendance"`
	}
	if err := json.Unmarshal([]byte(check("GET", "/clubs/"+clubCreated.ID+"/analytics", tokClubMentor, "", 200)), &coverage); err != nil || coverage.Rate != 100 || coverage.Count != 2 {
		t.Fatalf("multi-session attendance %+v %v", coverage, err)
	}
	check("POST", formPath+"/responses", tokStudentA, `{"responses":[{"fieldDefinitionId":"`+doc.Fields[0].FieldDefinitionID+`","value":"Very good"}]}`, 201)
	if !strings.Contains(check("GET", formPath+"/my-response", tokStudentA, "", 200), `"value":"Very good"`) || strings.Contains(check("GET", formPath+"/my-response", tokStudentB, "", 200), "Very good") {
		t.Fatal("response value or ownership mismatch")
	}
	if rec := doJSONReq(t, router, http.MethodPost, "/v1/events/"+evCreated.ID+"/results/draft", tokClubAdmin, `{}`); rec.Code != 200 {
		t.Fatalf("save results draft: got %d (%s)", rec.Code, rec.Body.String())
	}

	publicResults := "/v1/events/public/" + eventSlug + "/results"
	if !strings.Contains(check("GET", publicResults, "", "", 200), `"event"`) {
		t.Fatal("missing results event")
	}
	var revisionID uuid.UUID
	if err := adminPool.QueryRow(ctx, `INSERT INTO event_result_revisions(result_set_id,revision_number,status,created_by,published_at,published_by) SELECT id,1,'PUBLISHED',$2,now(),$2 FROM event_result_sets WHERE event_id=$1 RETURNING id`, evCreated.ID, clubAdmin).Scan(&revisionID); err != nil {
		t.Fatal(err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO event_awards(revision_id,title,award_type,placement) VALUES ($1,'Gold','RANKED_PLACEMENT',1)`, revisionID); err != nil {
		t.Fatal(err)
	}
	if _, err := adminPool.Exec(ctx, `UPDATE event_result_sets SET status='PUBLISHED',active_published_revision_id=$2 WHERE event_id=$1`, evCreated.ID, revisionID); err != nil {
		t.Fatal(err)
	}
	if results := check("GET", publicResults, "", "", 200); !strings.Contains(results, "Gold") || !strings.Contains(results, `"podium"`) {
		t.Fatal(results)
	}
	if _, err := adminPool.Exec(ctx, `UPDATE event_result_sets SET status='WITHDRAWN' WHERE event_id=$1`, evCreated.ID); err != nil {
		t.Fatal(err)
	}
	if results := check("GET", publicResults, "", "", 200); strings.Contains(results, "Gold") || !strings.Contains(results, "WITHDRAWN") {
		t.Fatalf("withdrawn result: %s", results)
	}
	// 7. Students & Projects
	if rec := doJSONReq(t, router, http.MethodPatch, "/v1/students/me/profile", tokStudentA, `{"headline":"Go Engineer"}`); rec.Code != 200 {
		t.Fatalf("PATCH student profile: got %d (%s)", rec.Code, rec.Body.String())
	}
	projRec := doJSONReq(t, router, http.MethodPost, "/v1/projects", tokStudentA, `{"title":"NST Go","tagline":"Fast API","description":"Migrated to Go"}`)
	if projRec.Code != 201 {
		t.Fatalf("POST /v1/projects: got %d (%s)", projRec.Code, projRec.Body.String())
	}
	var projCreated struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(projRec.Body).Decode(&projCreated); err != nil {
		t.Fatal(err)
	}
	check("POST", "/v1/projects/"+projCreated.ID+"/publish", tokStudentA, `{"rightsConfirmed":true}`, 400)
	check("POST", "/v1/projects", tokStudentA, `{"title":"No links","tagline":"demo","description":"Test","publishNow":true,"rightsConfirmed":true}`, 400)
	const profile = "/v1/students/me/profile"
	const curate = "/v1/students/me/curation"
	check("PATCH", profile, tokStudentA, `{"external_links":[{"type":"github","url":"https://github.com/example"}],"skills":["Go"]}`, 200)
	check("PATCH", profile, tokStudentA, `{"external_links":[{"type":"bad","url":"javascript:invalid"}]}`, 400)
	for _, id := range []string{projCreated.ID, uuid.NewString()} {
		check("POST", curate, tokStudentA, `{"item_type":"PROJECT","source_id":"`+id+`","is_featured":true}`, 200)
	}
	for _, bad := range []string{"{}", `{"items":[]}`} {
		check("POST", curate, tokStudentA, bad, 400)
	}
	editor := check("GET", profile, tokStudentA, "", 200)
	var loaded struct {
		Curated []json.RawMessage `json:"curated_items"`
		Profile struct {
			Links []struct{ URL string } `json:"external_links"`
		}
		User struct{ ID string }
	}
	if err := json.Unmarshal([]byte(editor), &loaded); err != nil || len(loaded.Curated) != 2 || len(loaded.Profile.Links) != 1 || loaded.User.ID != studentA.String() {
		t.Fatalf("bad editor response %s: %v", editor, err)
	}
	firstSlug := "stu-a-" + studentA.String()[:6]
	lastSlug := "final-" + studentA.String()[:10]
	for _, next := range []string{"middle-" + studentA.String()[:10], lastSlug} {
		check("POST", "/v1/students/me/handle", tokStudentA, `{"slug":"`+next+`"}`, 200)
	}
	check("PATCH", "/v1/students/me/visibility", tokStudentA, `{"section_visibility":{"identity":true,"skills":true,"links":true}}`, 200)
	if !strings.Contains(check("GET", "/v1/students/"+firstSlug, "", "", 200), lastSlug) {
		t.Fatal("old slug did not resolve to current profile")
	}
	if !strings.Contains(check("GET", "/v1/students/"+lastSlug, "", "", 200), "github.com/example") {
		t.Fatal("public link missing")
	}
	for _, filter := range []string{"skill=Go", "skill=Go&offset=1", "program_code=missing", "graduation_year=1", "skill=missing"} {
		list := check("GET", "/v1/students?search="+lastSlug+"&limit=1&"+filter, "", "", 200)
		if strings.Contains(list, lastSlug) != (filter == "skill=Go") {
			t.Fatalf("directory %s: %s", filter, list)
		}
	}
	check("PATCH", "/v1/students/me/visibility", tokStudentA, `{"section_visibility":{"links":false,"skills":false}}`, 200)
	if strings.Contains(check("GET", "/v1/students/"+lastSlug, "", "", 200), "github.com/example") {
		t.Fatal("hidden link exposed")
	}
	slug := "demo-" + projCreated.ID
	check("PUT", "/v1/projects/"+projCreated.ID, tokStudentA, `{"customSlug":"`+slug+`","galleryImageUrls":["https://example.org/img"],"developmentStatus":"LIVE","links":[{"type":"DEMO","url":"https://example.org"}]}`, 200)
	for _, viewer := range []string{"", tokStudentB} {
		check("GET", "/v1/projects/"+slug, viewer, "", 404)
	}
	detail := check("GET", "/v1/projects/"+slug, tokStudentA, "", 200)
	if !strings.Contains(detail, "https://example.org/img") || !strings.Contains(detail, "DEMO") {
		t.Fatal(detail)
	}
	check("POST", "/v1/projects/"+projCreated.ID+"/publish", tokStudentA, `{"rightsConfirmed":false}`, 400)
	check("PATCH", "/v1/projects/"+projCreated.ID, tokStudentA, `{"publishNow":true,"rightsConfirmed":true}`, 200)
	if result := check("GET", "/v1/projects/"+slug, "", "", 200); !strings.Contains(result, `"author"`) {
		t.Fatal(result)
	}
	var mine struct {
		Owned []struct {
			ID    string
			Links []json.RawMessage
		}
		Contributing []json.RawMessage
	}
	if err := json.Unmarshal([]byte(check("GET", "/v1/projects/my", tokStudentA, "", 200)), &mine); err != nil || len(mine.Owned) != 1 || len(mine.Owned[0].Links) != 1 || mine.Contributing == nil {
		t.Fatalf("project collection: %+v %v", mine, err)
	}
	if list := check("GET", "/v1/projects?search=NST%20Go", "", "", 200); !strings.Contains(list, `"author"`) || !strings.Contains(list, `"pagination"`) {
		t.Fatal(list)
	}
	if cats := check("GET", "/v1/projects/categories", "", "", 200); !strings.HasPrefix(cats, "[") {
		t.Fatal(cats)
	}
	for _, path := range []string{"manage", "eligible-participants", "eligible-teams"} {
		check("GET", "/v1/events/"+evCreated.ID+"/results/"+path, tokClubAdmin, "", 200)
	}
	check("PATCH", "/v1/notifications/preferences", tokStudentA, `{"event_reminders":false}`, 200)
	prefs := check("PATCH", "/v1/notifications/preferences", tokStudentA, `{"attendance_alerts":false}`, 200)
	if !strings.Contains(prefs, `"event_reminders":false`) {
		t.Fatal(prefs)
	}
	if rec := doJSONReq(t, router, http.MethodDelete, "/v1/projects/"+projCreated.ID, tokStudentB, ""); rec.Code != 404 {
		t.Fatalf("cross-user delete project: got %d want 404", rec.Code)
	}
	if rec := doJSONReq(t, router, http.MethodGet, "/v1/admin/projects", tokFaculty, ""); rec.Code != 200 {
		t.Fatalf("FACULTY_ADMIN /v1/admin/projects: got %d (%s)", rec.Code, rec.Body.String())
	}

	// 8. Admin analytics & CSV import
	if rec := doJSONReq(t, router, http.MethodGet, "/v1/admin/analytics/access", tokClubMentor, ""); rec.Code != 403 {
		t.Fatalf("FACULTY_MENTOR admin analytics: got %d want 403", rec.Code)
	}
	if rec := doJSONReq(t, router, http.MethodGet, "/v1/admin/analytics/access", tokClubAdmin, ""); rec.Code != 200 {
		t.Fatalf("CLUB_ADMIN admin analytics: got %d (%s)", rec.Code, rec.Body.String())
	}

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "students.csv")
	_, _ = fw.Write([]byte("email\ncsv_" + uuid.New().String()[:6] + "@adypu.edu.in\n"))
	_ = mw.Close()
	csvReq := httptest.NewRequest(http.MethodPost, "/v1/admin/students/import", &buf)
	csvReq.Header.Set("Content-Type", mw.FormDataContentType())
	csvReq.Header.Set("Authorization", "Bearer "+tokPlatform)
	csvReq.Header.Set("X-App-Version", "1.0.0")
	csvRec := httptest.NewRecorder()
	router.ServeHTTP(csvRec, csvReq)
	if csvRec.Code != 200 {
		t.Fatalf("CSV import: got %d (%s)", csvRec.Code, csvRec.Body.String())
	}
}
