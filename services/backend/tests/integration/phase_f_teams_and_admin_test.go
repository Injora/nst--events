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

func TestPhaseFTeamsLifecycleConcurrencyAndNotifications(t *testing.T) {
	ctx, appPool, adminPool, cfg, _, authSvc := setupPhaseDTestEnv(t)
	router := server.NewRouter(server.RouterDeps{
		Config:      cfg,
		Health:      database.NewHealthChecker(appPool, nil),
		RateLimiter: middleware.NoopRateLimiter{},
		Pool:        appPool,
		AuthService: authSvc,
	})

	clubID := uuid.New()
	eventID := uuid.New()
	fdID := uuid.New()
	leaderID := uuid.New()
	stu2 := uuid.New()
	stu3 := uuid.New()
	stu4 := uuid.New()
	stu5 := uuid.New()
	adminID := uuid.New()
	platformAdminID := uuid.New()
	allUsers := []uuid.UUID{leaderID, stu2, stu3, stu4, stu5, adminID, platformAdminID}

	defer func() {
		uidStrs := make([]string, len(allUsers))
		for i, u := range allUsers {
			uidStrs[i] = u.String()
		}
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM notification_jobs WHERE payload->>'user_id' = ANY($1::text[])`, uidStrs)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM notifications WHERE user_id = ANY($1::uuid[])`, allUsers)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM audit_logs WHERE actor_id = ANY($1::uuid[])`, allUsers)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM event_registration_responses WHERE field_definition_id = $1`, fdID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM event_registrations WHERE event_id = $1`, eventID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM teams WHERE event_id = $1`, eventID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM event_form_fields WHERE event_id = $1`, eventID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM field_definitions WHERE id = $1`, fdID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM events WHERE id = $1`, eventID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM clubs WHERE id = $1`, clubID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM users WHERE id = ANY($1::uuid[])`, allUsers)
	}()

	seedUser := func(id uuid.UUID, role, tag string) string {
		if _, err := adminPool.Exec(ctx,
			`INSERT INTO users (id, google_sub, email, full_name, global_role, updated_at) VALUES ($1, $2, $3, $4, $5::"GlobalRole", now())`,
			id, "sub-"+id.String(), tag+"-"+id.String()[:8]+"@adypu.edu.in", "User "+tag, role,
		); err != nil {
			t.Fatalf("seed user %s: %v", tag, err)
		}
		tok, err := authSvc.JWT().Sign(id, 1)
		if err != nil {
			t.Fatalf("sign %s: %v", tag, err)
		}
		return tok
	}

	tokLeader := seedUser(leaderID, "STUDENT", "lead")
	tokStu2 := seedUser(stu2, "STUDENT", "s2")
	tokStu3 := seedUser(stu3, "STUDENT", "s3")
	tokStu4 := seedUser(stu4, "STUDENT", "s4")
	tokStu5 := seedUser(stu5, "STUDENT", "s5")
	_ = seedUser(adminID, "STUDENT", "ca")
	tokPlatformAdmin := seedUser(platformAdminID, "PLATFORM_ADMIN", "pa")

	if _, err := adminPool.Exec(ctx, `INSERT INTO clubs (id, name, description, updated_at) VALUES ($1, $2, 'Club', now())`, clubID, "TClub "+clubID.String()[:6]); err != nil {
		t.Fatalf("seed club: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO club_memberships (id, club_id, user_id, role) VALUES (gen_random_uuid(), $1, $2, 'CLUB_ADMIN')`, clubID, adminID); err != nil {
		t.Fatalf("seed admin membership: %v", err)
	}
	// Team event with max_capacity=1 team, min_team_size=2, max_team_size=2.
	if _, err := adminPool.Exec(ctx, `
		INSERT INTO events (
			id, title, slug, state, visibility, event_type,
			registration_type, registration_mode, audience, max_capacity,
			start_time, end_time, registration_start_time, registration_end_time,
			metadata, created_by, updated_at
		) VALUES (
			$1, 'Team Cap Event', $2, 'PUBLISHED', 'PUBLIC', 'HACKATHON',
			'TEAM', 'REQUIRED', 'ALL_STUDENTS', 1,
			now() + interval '2 days', now() + interval '3 days',
			now() - interval '1 hour', now() + interval '1 day',
			'{"minimum_team_size":2,"maximum_team_size":2}'::jsonb, $3, now()
		)
	`, eventID, "team-cap-"+eventID.String()[:8], adminID); err != nil {
		t.Fatalf("seed event: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO event_clubs (event_id, club_id, is_primary) VALUES ($1, $2, true)`, eventID, clubID); err != nil {
		t.Fatalf("seed event_club: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO field_definitions (id, key, label, field_type, is_reusable, created_by_club_id) VALUES ($1, $2, 'Role', 'TEXT', true, $3)`, fdID, "role_"+fdID.String()[:6], clubID); err != nil {
		t.Fatalf("seed fd: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO event_form_fields (id, event_id, field_definition_id, is_required, "order") VALUES (gen_random_uuid(), $1, $2, true, 1)`, eventID, fdID); err != nil {
		t.Fatalf("seed eff: %v", err)
	}

	// 1. Create team (missing required field -> 400, no team created; valid -> 201).
	badCreate := doJSONReq(t, router, http.MethodPost, "/v1/events/"+eventID.String()+"/teams", tokLeader, `{"team_name":"Alpha Squad"}`)
	if badCreate.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing required form field, got %d: %s", badCreate.Code, badCreate.Body.String())
	}

	createBody := `{"team_name":"Alpha Squad","responses":[{"fieldDefinitionId":"` + fdID.String() + `","value":"Backend"}]}`
	recCreate := doJSONReq(t, router, http.MethodPost, "/v1/events/"+eventID.String()+"/teams", tokLeader, createBody)
	if recCreate.Code != http.StatusCreated {
		t.Fatalf("create team status = %d: %s", recCreate.Code, recCreate.Body.String())
	}
	var created struct {
		TeamID string `json:"team_id"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal(recCreate.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create team: %v", err)
	}
	team1ID := created.TeamID

	// 2. Concurrent joins at team capacity (max_team_size=2): stu2 & stu3 race for the 1 remaining slot.
	joinBody := `{"eventId":"` + eventID.String() + `","responses":[{"fieldDefinitionId":"` + fdID.String() + `","value":"Frontend"}]}`
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for idx, tok := range []string{tokStu2, tokStu3} {
		wg.Add(1)
		go func(i int, token string) {
			defer wg.Done()
			res := doJSONReq(t, router, http.MethodPost, "/v1/teams/"+team1ID+"/join", token, joinBody)
			codes[i] = res.Code
		}(idx, tok)
	}
	wg.Wait()

	createdCnt, rejectedCnt := 0, 0
	for _, c := range codes {
		switch c {
		case http.StatusCreated:
			createdCnt++
		case http.StatusBadRequest:
			rejectedCnt++
		default:
			t.Fatalf("unexpected concurrent join status %d", c)
		}
	}
	if createdCnt != 1 || rejectedCnt != 1 {
		t.Fatalf("expected 1 join 201 and 1 TEAM_FULL 400, got codes=%v", codes)
	}

	// Determine winner and loser so we can test duplicate membership + failed notification rollback.
	winnerID, winnerTok, loserID := stu2, tokStu2, stu3
	var stu2Count int
	if err := adminPool.QueryRow(ctx, `SELECT COUNT(*)::int FROM event_registrations WHERE team_id = $1 AND user_id = $2 AND deleted_at IS NULL`, team1ID, stu2).Scan(&stu2Count); err != nil {
		t.Fatalf("check join winner: %v", err)
	}
	if stu2Count == 0 {
		winnerID, winnerTok, loserID = stu3, tokStu3, stu2
	}

	// Failed join must emit 0 notifications for loserID.
	var loserNotifs int
	if err := adminPool.QueryRow(ctx, `SELECT COUNT(*)::int FROM notifications WHERE user_id = $1`, loserID).Scan(&loserNotifs); err != nil {
		t.Fatalf("count loser notifs: %v", err)
	}
	if loserNotifs != 0 {
		t.Fatalf("expected 0 notifications for failed join, got %d", loserNotifs)
	}

	// Winner should have 1 TEAM_REGISTERED notification (and 1 job).
	var winnerNotifs int
	if err := adminPool.QueryRow(ctx, `SELECT COUNT(*)::int FROM notifications WHERE user_id = $1 AND type = 'TEAM_REGISTERED'`, winnerID).Scan(&winnerNotifs); err != nil {
		t.Fatalf("count winner notifs: %v", err)
	}
	if winnerNotifs != 1 {
		t.Fatalf("expected 1 TEAM_REGISTERED notification for winner, got %d", winnerNotifs)
	}

	// Duplicate membership prevention.
	dupJoin := doJSONReq(t, router, http.MethodPost, "/v1/teams/"+team1ID+"/join", winnerTok, joinBody)
	if dupJoin.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 duplicate join, got %d: %s", dupJoin.Code, dupJoin.Body.String())
	}

	// 3. Create second team (Beta Squad) -> waitlisted (max_capacity=1 team).
	create2Body := `{"team_name":"Beta Squad","responses":[{"fieldDefinitionId":"` + fdID.String() + `","value":"ML"}]}`
	recCreate2 := doJSONReq(t, router, http.MethodPost, "/v1/events/"+eventID.String()+"/teams", tokStu4, create2Body)
	if recCreate2.Code != http.StatusCreated {
		t.Fatalf("create team2 status = %d: %s", recCreate2.Code, recCreate2.Body.String())
	}
	var created2 struct {
		TeamID string `json:"team_id"`
		Status string `json:"status"`
	}
	_ = json.Unmarshal(recCreate2.Body.Bytes(), &created2)
	if created2.Status != "FORMING" {
		t.Fatalf("expected Beta Squad FORMING at 1/2 min_team_size, got %q", created2.Status)
	}
	team2ID := created2.TeamID

	// stu5 joins Beta Squad -> reaches min_team_size=2 and becomes WAITLISTED (max_capacity=1).
	join2 := doJSONReq(t, router, http.MethodPost, "/v1/teams/"+team2ID+"/join", tokStu5, joinBody)
	if join2.Code != http.StatusCreated {
		t.Fatalf("stu5 join team2 status = %d: %s", join2.Code, join2.Body.String())
	}
	var join2Res struct {
		Status string `json:"status"`
	}
	_ = json.Unmarshal(join2.Body.Bytes(), &join2Res)
	if join2Res.Status != "WAITLISTED" {
		t.Fatalf("expected stu5 join to put Beta Squad into WAITLISTED, got %q", join2Res.Status)
	}

	// 4. Leadership transfer authorization: non-leader rejected (400), leader succeeds (200) + notification.
	badTransfer := doJSONReq(t, router, http.MethodPost, "/v1/teams/"+team1ID+"/transfer-leadership", winnerTok, `{"new_leader_id":"`+leaderID.String()+`"}`)
	if badTransfer.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 non-leader transfer, got %d", badTransfer.Code)
	}
	okTransfer := doJSONReq(t, router, http.MethodPost, "/v1/teams/"+team1ID+"/transfer-leadership", tokLeader, `{"new_leader_id":"`+winnerID.String()+`"}`)
	if okTransfer.Code != http.StatusOK {
		t.Fatalf("expected 200 leader transfer, got %d: %s", okTransfer.Code, okTransfer.Body.String())
	}
	var leadNotifs int
	if err := adminPool.QueryRow(ctx, `SELECT COUNT(*)::int FROM notifications WHERE user_id = $1 AND type = 'TEAM_LEADERSHIP_TRANSFERRED'`, winnerID).Scan(&leadNotifs); err != nil {
		t.Fatalf("count transfer notif: %v", err)
	}
	if leadNotifs != 1 {
		t.Fatalf("expected 1 TEAM_LEADERSHIP_TRANSFERRED notif, got %d", leadNotifs)
	}

	// 5. New leader removes original leader -> TEAM_MEMBER_REMOVED notif + Beta Squad promoted if eligible,
	// or admin cancels Alpha Squad -> Beta Squad promoted with WAITLIST_PROMOTED.
	remRes := doJSONReq(t, router, http.MethodDelete, "/v1/teams/"+team1ID+"/members/"+leaderID.String(), winnerTok, "")
	if remRes.Code != http.StatusNoContent {
		t.Fatalf("expected 204 remove member, got %d: %s", remRes.Code, remRes.Body.String())
	}
	var remNotifs int
	if err := adminPool.QueryRow(ctx, `SELECT COUNT(*)::int FROM notifications WHERE user_id = $1 AND type = 'TEAM_MEMBER_REMOVED'`, leaderID).Scan(&remNotifs); err != nil {
		t.Fatalf("count remove notif: %v", err)
	}
	if remNotifs != 1 {
		t.Fatalf("expected 1 TEAM_MEMBER_REMOVED notif, got %d", remNotifs)
	}

	// Leader leaves Alpha Squad -> team dissolves (CANCELLED) -> Beta Squad promoted to REGISTERED.
	leaveRes := doJSONReq(t, router, http.MethodDelete, "/v1/teams/"+team1ID+"/leave", winnerTok, "")
	if leaveRes.Code != http.StatusNoContent {
		t.Fatalf("expected 204 leader leave, got %d: %s", leaveRes.Code, leaveRes.Body.String())
	}
	var team2Status string
	if err := adminPool.QueryRow(ctx, `SELECT status::text FROM teams WHERE id = $1`, team2ID).Scan(&team2Status); err != nil {
		t.Fatalf("check team2 status: %v", err)
	}
	if team2Status != "REGISTERED" {
		t.Fatalf("expected Beta Squad promoted to REGISTERED, got %q", team2Status)
	}
	var promoNotifs int
	if err := adminPool.QueryRow(ctx, `SELECT COUNT(*)::int FROM notifications WHERE user_id IN ($1, $2) AND type = 'WAITLIST_PROMOTED'`, stu4, stu5).Scan(&promoNotifs); err != nil {
		t.Fatalf("count promoted notifs: %v", err)
	}
	if promoNotifs != 2 {
		t.Fatalf("expected 2 WAITLIST_PROMOTED notifs for Beta Squad, got %d", promoNotifs)
	}

	// 6. Admin remove member & admin cancel team (PLATFORM_ADMIN).
	adminRem := doJSONReq(t, router, http.MethodDelete, "/v1/admin/teams/"+team2ID+"/members/"+stu5.String(), tokPlatformAdmin, "")
	if adminRem.Code != http.StatusNoContent {
		t.Fatalf("expected 204 admin remove member, got %d: %s", adminRem.Code, adminRem.Body.String())
	}
	adminCancel := doJSONReq(t, router, http.MethodPost, "/v1/admin/teams/"+team2ID+"/cancel", tokPlatformAdmin, `{}`)
	if adminCancel.Code != http.StatusOK {
		t.Fatalf("expected 200 admin cancel team, got %d: %s", adminCancel.Code, adminCancel.Body.String())
	}
}

func TestPhaseFTeamsDEC07AuthorizationAndIsolation(t *testing.T) {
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
	teamID := uuid.New()
	leaderID := uuid.New()
	outsiderID := uuid.New()
	globalMentorID := uuid.New()
	primaryMentorID := uuid.New()
	secondaryMentorID := uuid.New()
	secondaryAdminID := uuid.New()
	primaryAdminID := uuid.New()
	allUsers := []uuid.UUID{leaderID, outsiderID, globalMentorID, primaryMentorID, secondaryMentorID, secondaryAdminID, primaryAdminID}

	defer func() {
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM student_profiles WHERE user_id = $1`, leaderID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM audit_logs WHERE actor_id = ANY($1::uuid[])`, allUsers)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM event_registrations WHERE event_id = $1`, eventID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM teams WHERE event_id = $1`, eventID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM events WHERE id = $1`, eventID)
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM clubs WHERE id = ANY($1::uuid[])`, []uuid.UUID{primaryClubID, secondaryClubID})
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM users WHERE id = ANY($1::uuid[])`, allUsers)
	}()

	seedUser := func(id uuid.UUID, role, tag string) string {
		if _, err := adminPool.Exec(ctx,
			`INSERT INTO users (id, google_sub, email, full_name, global_role, updated_at) VALUES ($1, $2, $3, $4, $5::"GlobalRole", now())`,
			id, "sub-"+id.String(), tag+"-"+id.String()[:8]+"@adypu.edu.in", "User "+tag, role,
		); err != nil {
			t.Fatalf("seed user %s: %v", tag, err)
		}
		tok, err := authSvc.JWT().Sign(id, 1)
		if err != nil {
			t.Fatalf("sign %s: %v", tag, err)
		}
		return tok
	}

	tokLeader := seedUser(leaderID, "STUDENT", "lead")
	if _, err := adminPool.Exec(ctx, `UPDATE student_profiles SET directory_listed = false, section_visibility = '{"identity": false, "clubs": false}'::jsonb WHERE user_id = $1`, leaderID); err != nil {
		t.Fatalf("seed private profile: %v", err)
	}
	tokOutsider := seedUser(outsiderID, "STUDENT", "out")
	tokGlobalMentor := seedUser(globalMentorID, "FACULTY_MENTOR", "gm")
	tokPrimaryMentor := seedUser(primaryMentorID, "STUDENT", "pm")
	tokSecondaryMentor := seedUser(secondaryMentorID, "STUDENT", "sm")
	tokSecondaryAdmin := seedUser(secondaryAdminID, "STUDENT", "sa")
	tokPrimaryAdmin := seedUser(primaryAdminID, "STUDENT", "pa")

	for _, cid := range []uuid.UUID{primaryClubID, secondaryClubID} {
		if _, err := adminPool.Exec(ctx, `INSERT INTO clubs (id, name, description, updated_at) VALUES ($1, $2, 'Club', now())`, cid, "C "+cid.String()[:6]); err != nil {
			t.Fatalf("seed club: %v", err)
		}
	}
	for _, m := range []struct {
		club, user uuid.UUID
		role       string
	}{
		{primaryClubID, primaryAdminID, "CLUB_ADMIN"},
		{primaryClubID, primaryMentorID, "FACULTY_MENTOR"},
		{secondaryClubID, secondaryAdminID, "CLUB_ADMIN"},
		{secondaryClubID, secondaryMentorID, "FACULTY_MENTOR"},
	} {
		if _, err := adminPool.Exec(ctx, `INSERT INTO club_memberships (id, club_id, user_id, role) VALUES (gen_random_uuid(), $1, $2, $3::"ClubRole")`, m.club, m.user, m.role); err != nil {
			t.Fatalf("seed membership: %v", err)
		}
	}

	if _, err := adminPool.Exec(ctx, `
		INSERT INTO events (
			id, title, slug, state, visibility, event_type,
			registration_type, registration_mode, audience, max_capacity,
			start_time, end_time, registration_start_time, registration_end_time,
			created_by, updated_at
		) VALUES (
			$1, 'DEC07 Team Event', $2, 'PUBLISHED', 'PUBLIC', 'WORKSHOP',
			'TEAM', 'REQUIRED', 'ALL_STUDENTS', 5,
			now() + interval '2 days', now() + interval '3 days',
			now() - interval '1 hour', now() + interval '1 day',
			$3, now()
		)
	`, eventID, "dec07-teams-"+eventID.String()[:8], primaryAdminID); err != nil {
		t.Fatalf("seed event: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `INSERT INTO event_clubs (event_id, club_id, is_primary) VALUES ($1, $2, true), ($1, $3, false)`, eventID, primaryClubID, secondaryClubID); err != nil {
		t.Fatalf("seed event_clubs: %v", err)
	}

	res := doJSONReq(t, router, http.MethodPost, "/v1/events/"+eventID.String()+"/teams", tokLeader, `{"team_name":"Gamma Squad"}`)
	if res.Code != http.StatusCreated {
		t.Fatalf("create team: %d %s", res.Code, res.Body.String())
	}
	var c struct {
		TeamID string `json:"team_id"`
	}
	_ = json.Unmarshal(res.Body.Bytes(), &c)
	teamID = uuid.MustParse(c.TeamID)

	// 1. Primary-club FACULTY_MENTOR can read directory & roster.
	pmList := doJSONReq(t, router, http.MethodGet, "/v1/events/"+eventID.String()+"/teams", tokPrimaryMentor, "")
	if pmList.Code != http.StatusOK {
		t.Fatalf("primary FACULTY_MENTOR listTeams expected 200, got %d: %s", pmList.Code, pmList.Body.String())
	}

	// 2. GlobalRole.FACULTY_MENTOR (no club membership) & secondary-club FACULTY_MENTOR cannot enumerate directory (403).
	gmList := doJSONReq(t, router, http.MethodGet, "/v1/events/"+eventID.String()+"/teams", tokGlobalMentor, "")
	if gmList.Code != http.StatusForbidden {
		t.Fatalf("GlobalRole.FACULTY_MENTOR listTeams expected 403, got %d", gmList.Code)
	}
	smList := doJSONReq(t, router, http.MethodGet, "/v1/events/"+eventID.String()+"/teams", tokSecondaryMentor, "")
	if smList.Code != http.StatusForbidden {
		t.Fatalf("secondary-club FACULTY_MENTOR listTeams expected 403, got %d", smList.Code)
	}

	// 3. Outsider student cannot enumerate directory (403) or read team without eventId (400),
	//    and with eventId gets masked leader_name ("Team Leader") + empty roster ([]).
	if outList := doJSONReq(t, router, http.MethodGet, "/v1/events/"+eventID.String()+"/teams", tokOutsider, ""); outList.Code != http.StatusForbidden {
		t.Fatalf("outsider listTeams expected 403, got %d", outList.Code)
	}
	if outNoEv := doJSONReq(t, router, http.MethodGet, "/v1/teams/"+teamID.String(), tokOutsider, ""); outNoEv.Code != http.StatusBadRequest {
		t.Fatalf("outsider getTeam without eventId expected 400, got %d", outNoEv.Code)
	}
	outWithEv := doJSONReq(t, router, http.MethodGet, "/v1/teams/"+teamID.String()+"?eventId="+eventID.String(), tokOutsider, "")
	if outWithEv.Code != http.StatusOK {
		t.Fatalf("outsider getTeam with eventId expected 200, got %d: %s", outWithEv.Code, outWithEv.Body.String())
	}
	var outDTO struct {
		LeaderName string `json:"leader_name"`
		Members    []any  `json:"members"`
	}
	_ = json.Unmarshal(outWithEv.Body.Bytes(), &outDTO)
	if outDTO.LeaderName != "Team Leader" || len(outDTO.Members) != 0 {
		t.Fatalf("expected masked leader_name and empty members for outsider, got %+v", outDTO)
	}

	// 4. Prohibited mutations: GlobalRole.FACULTY_MENTOR, primary ClubRole.FACULTY_MENTOR, and secondary CLUB_ADMIN get 403 on all /v1/admin/teams/* routes.
	for _, tc := range []struct {
		name  string
		token string
	}{
		{"global_faculty_mentor", tokGlobalMentor},
		{"primary_faculty_mentor", tokPrimaryMentor},
		{"secondary_club_admin", tokSecondaryAdmin},
	} {
		for _, ep := range []struct {
			method, path, body string
		}{
			{http.MethodPost, "/v1/admin/teams/" + teamID.String() + "/promote-waitlist", `{}`},
			{http.MethodPost, "/v1/admin/teams/" + teamID.String() + "/cancel", `{}`},
			{http.MethodDelete, "/v1/admin/teams/" + teamID.String() + "/members/" + leaderID.String(), ""},
			{http.MethodPost, "/v1/admin/teams/" + teamID.String() + "/transfer-leadership", `{"new_leader_id":"` + leaderID.String() + `"}`},
		} {
			r := doJSONReq(t, router, ep.method, ep.path, tc.token, ep.body)
			if r.Code != http.StatusForbidden {
				t.Fatalf("%s %s %s expected 403, got %d: %s", tc.name, ep.method, ep.path, r.Code, r.Body.String())
			}
		}
	}

	// 5. Phase D GET /v1/teams/{id}/invitations compat stub still works for leader and rejects non-leader.
	invLeader := doJSONReq(t, router, http.MethodGet, "/v1/teams/"+teamID.String()+"/invitations", tokLeader, "")
	if invLeader.Code != http.StatusOK || strings.TrimSpace(invLeader.Body.String()) != "[]" {
		t.Fatalf("leader invitations expected 200 [], got %d %s", invLeader.Code, invLeader.Body.String())
	}
	invMentor := doJSONReq(t, router, http.MethodGet, "/v1/teams/"+teamID.String()+"/invitations", tokPrimaryMentor, "")
	if invMentor.Code != http.StatusForbidden {
		t.Fatalf("non-leader invitations expected 403, got %d", invMentor.Code)
	}
	_ = tokPrimaryAdmin
}
