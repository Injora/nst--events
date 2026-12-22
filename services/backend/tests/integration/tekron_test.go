//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"net/textproto"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nst-sdc/nst--events/services/backend/internal/config"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/server"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/tekron"
)

// smtpSink is a minimal SMTP server that records the plain-text part of each message per recipient.
type smtpSink struct {
	addr string
	mu   sync.Mutex
	sent map[string][]string
}

func startSMTPSink(t *testing.T) *smtpSink {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("smtp sink: %v", err)
	}
	t.Cleanup(func() { _ = l.Close() })
	s := &smtpSink{addr: l.Addr().String(), sent: map[string][]string{}}
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go s.serve(conn)
		}
	}()
	return s
}

func (s *smtpSink) serve(conn net.Conn) {
	c := textproto.NewConn(conn)
	defer func() { _ = c.Close() }()
	_ = c.PrintfLine("220 sink")
	var rcpt string
	for {
		line, err := c.ReadLine()
		if err != nil {
			return
		}
		switch verb := strings.ToUpper(line); {
		case strings.HasPrefix(verb, "RCPT"):
			rcpt = line[strings.Index(line, "<")+1 : strings.Index(line, ">")]
			_ = c.PrintfLine("250 OK")
		case verb == "DATA":
			_ = c.PrintfLine("354 go")
			raw, err := c.ReadDotBytes()
			if err != nil {
				return
			}
			s.record(rcpt, raw)
			_ = c.PrintfLine("250 OK")
		case verb == "QUIT":
			_ = c.PrintfLine("221 bye")
			return
		default:
			_ = c.PrintfLine("250 OK")
		}
	}
}

func (s *smtpSink) record(rcpt string, raw []byte) {
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return
	}
	_, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if err != nil {
		return
	}
	part, err := multipart.NewReader(msg.Body, params["boundary"]).NextPart()
	if err != nil {
		return
	}
	text, _ := io.ReadAll(part)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sent[rcpt] = append(s.sent[rcpt], string(text))
}

func (s *smtpSink) signInToken(t *testing.T, email string) string {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	msgs := s.sent[email]
	for i := len(msgs) - 1; i >= 0; i-- {
		if _, after, ok := strings.Cut(msgs[i], "/tekron/login#token="); ok {
			return strings.Fields(after)[0]
		}
	}
	t.Fatalf("no sign-in link captured for %s", email)
	return ""
}

type tekronReq struct {
	method, path, token, body, contentType, remoteAddr string
	cookie                                             *http.Cookie
	noPlatform                                         bool
}

func doTekron(h http.Handler, r tekronReq) *httptest.ResponseRecorder {
	req := httptest.NewRequest(r.method, "/v1/tekron"+r.path, strings.NewReader(r.body))
	req.Header.Set("X-App-Version", "1.0.0")
	if !r.noPlatform {
		req.Header.Set("X-Client-Platform", "web")
	}
	if r.contentType == "" {
		r.contentType = "application/json"
	}
	req.Header.Set("Content-Type", r.contentType)
	if r.token != "" {
		req.Header.Set("Authorization", "Bearer "+r.token)
	}
	if r.cookie != nil {
		req.AddCookie(r.cookie)
	}
	if r.remoteAddr != "" {
		req.RemoteAddr = r.remoteAddr
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func wantStatus(t *testing.T, step string, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("%s: got %d want %d: %s", step, rec.Code, want, rec.Body.String())
	}
}

type tekronImport struct {
	TotalRows    int   `json:"total_rows"`
	Added        int   `json:"added"`
	Duplicates   int   `json:"duplicates"`
	InvalidRows  int   `json:"invalid_rows"`
	InvalidLines []int `json:"invalid_lines"`
	EmailsQueued int   `json:"emails_queued"`
}

type tekronMe struct {
	Email   string `json:"email"`
	Profile struct {
		Name        *string `json:"name"`
		College     *string `json:"college"`
		Phone       *string `json:"phone"`
		IsOnboarded bool    `json:"is_onboarded"`
	} `json:"profile"`
	Registrations []struct {
		Status string `json:"status"`
		Source string `json:"source"`
		Event  struct {
			ID string `json:"id"`
		} `json:"event"`
	} `json:"registrations"`
}

func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func TestTekronEndToEnd(t *testing.T) {
	ctx, appPool, adminPool, cfg, _, authSvc := setupPhaseDTestEnv(t)
	sink := startSMTPSink(t)
	cfg.SMTPAddr = sink.addr
	cfg.SMTPFrom = &mail.Address{Name: "Tekron 3.0", Address: "tekron@localhost"}

	suffix := uuid.NewString()[:8]
	ext := "ext." + suffix + "@example.com"
	other := "other." + suffix + "@example.org"
	flood := "flood." + suffix + "@example.net"
	platformAdmin, clubAdmin, student, clubID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	evImport, evUnstop, evDirect, evDraft := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	events := []uuid.UUID{evImport, evUnstop, evDirect, evDraft}

	t.Cleanup(func() {
		cleanCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		clean := func(q string, arg any) {
			if _, err := adminPool.Exec(cleanCtx, q, arg); err != nil {
				t.Errorf("cleanup %s: %v", q, err)
			}
		}
		clean(`DELETE FROM tekron_registrations WHERE tekron_event_id = ANY($1)`, events)
		clean(`DELETE FROM tekron_events WHERE id = ANY($1)`, events)
		clean(`DELETE FROM tekron_profiles WHERE email LIKE '%' || $1 || '%'`, suffix)
		clean(`DELETE FROM tekron_email_logs WHERE recipient_email LIKE '%' || $1 || '%'`, suffix)
		clean(`DELETE FROM tekron_auth_tokens WHERE email LIKE '%' || $1 || '%'`, suffix)
		clean(`DELETE FROM club_memberships WHERE club_id = $1`, clubID)
		clean(`DELETE FROM clubs WHERE id = $1`, clubID)
		clean(`DELETE FROM users WHERE id = ANY($1)`, []uuid.UUID{platformAdmin, clubAdmin, student})
	})

	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := adminPool.Exec(ctx, q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	seedUser := func(id uuid.UUID, role string) string {
		exec(`INSERT INTO users (id, google_sub, email, full_name, global_role, updated_at) VALUES ($1, $2, $3, 'Tekron Test', $4::"GlobalRole", now())`,
			id, "sub-"+id.String(), "tk-"+id.String()[:8]+"@adypu.edu.in", role)
		tok, err := authSvc.JWT().Sign(id, 1)
		if err != nil {
			t.Fatalf("sign: %v", err)
		}
		return tok
	}
	tokPlatform := seedUser(platformAdmin, "PLATFORM_ADMIN")
	tokClubAdmin := seedUser(clubAdmin, "STUDENT")
	tokStudent := seedUser(student, "STUDENT")
	exec(`INSERT INTO clubs (id, name, status) VALUES ($1, $2, 'ACTIVE')`, clubID, "Tekron Club "+suffix)
	exec(`INSERT INTO club_memberships (id, club_id, user_id, role) VALUES (gen_random_uuid(), $1, $2, 'CLUB_ADMIN')`, clubID, clubAdmin)
	for i, e := range []struct {
		id          uuid.UUID
		unstop      any
		eventStatus string
	}{
		{evImport, "https://unstop.com/a", "published"},
		{evUnstop, "https://unstop.com/b", "published"},
		{evDirect, nil, "published"},
		{evDraft, nil, "draft"},
	} {
		exec(`INSERT INTO tekron_events (id, title, slug, description, venue, start_time, end_time, unstop_url, status)
			VALUES ($1, $2, $2, 'd', 'v', now() + interval '1 day', now() + interval '2 days', $3, $4)`,
			e.id, "tk-"+suffix+"-"+string(rune('a'+i)), e.unstop, e.eventStatus)
	}

	mailer := tekron.NewMailer(appPool, cfg, slog.Default())
	newRouter := func(c config.Config) http.Handler {
		return server.NewRouter(server.RouterDeps{
			Config:       c,
			Health:       database.NewHealthChecker(appPool, nil),
			RateLimiter:  middleware.NoopRateLimiter{},
			Pool:         appPool,
			AuthService:  authSvc,
			TekronMailer: mailer,
		})
	}
	router := newRouter(cfg)

	upload := func(token string, event uuid.UUID, csv string) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		fw, err := mw.CreateFormFile("file", "r.csv")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.WriteString(fw, csv)
		_ = mw.Close()
		return doTekron(router, tekronReq{method: http.MethodPost, path: "/admin/events/" + event.String() + "/import",
			token: token, body: buf.String(), contentType: mw.FormDataContentType()})
	}
	importOK := func(step, token string, event uuid.UUID, csv string) tekronImport {
		t.Helper()
		rec := upload(token, event, csv)
		wantStatus(t, step, rec, http.StatusOK)
		var out tekronImport
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	header := "Name,Email,Mobile,College,Team Name,Registration ID\n"
	csv := header +
		"Ext Student," + ext + ",+91 98000 00001,\"Test College, Pune\",Nulls,R1\n" +
		"Other Student," + other + ",9800000002,Other College,Nulls,R1\n" +
		"Ext Again," + strings.ToUpper(ext) + ",9800000001,X,Nulls,R1\n" +
		"Broken,not-an-email,1,Y,,R2\n"

	// Admin authorization.
	wantStatus(t, "student import", upload(tokStudent, evImport, csv), http.StatusForbidden)
	for _, p := range []string{"/admin/events", "/admin/emails"} {
		wantStatus(t, "student "+p, doTekron(router, tekronReq{method: http.MethodGet, path: p, token: tokStudent}), http.StatusForbidden)
		wantStatus(t, "anonymous "+p, doTekron(router, tekronReq{method: http.MethodGet, path: p}), http.StatusUnauthorized)
		wantStatus(t, "platform "+p, doTekron(router, tekronReq{method: http.MethodGet, path: p, token: tokPlatform}), http.StatusOK)
	}

	// Import as a club admin.
	got := importOK("first import", tokClubAdmin, evImport, csv)
	if got.TotalRows != 4 || got.Added != 2 || got.Duplicates != 1 || got.InvalidRows != 1 || got.EmailsQueued != 2 ||
		len(got.InvalidLines) != 1 || got.InvalidLines[0] != 5 {
		t.Fatalf("first import summary = %+v", got)
	}
	var rows int
	if err := adminPool.QueryRow(ctx, `SELECT count(*) FROM tekron_registrations
		WHERE tekron_event_id = $1 AND source = 'unstop_csv' AND status = 'registered' AND team_name = 'Nulls'`, evImport).Scan(&rows); err != nil || rows != 2 {
		t.Fatalf("registration rows = %d (%v)", rows, err)
	}

	// Mailer.
	runCtx, stop := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); mailer.Run(runCtx) }()
	t.Cleanup(func() { stop(); <-done })
	waitSent := func(email string) (body string) {
		t.Helper()
		var status string
		for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(25 * time.Millisecond) {
			err := adminPool.QueryRow(ctx, `SELECT status, coalesce(body_text, '') FROM tekron_email_logs
				WHERE recipient_email = $1 AND template = 'welcome'`, email).Scan(&status, &body)
			if err == nil && status == "sent" {
				return body
			}
		}
		t.Fatalf("welcome mail to %s never sent (status %q)", email, status)
		return ""
	}
	link := cfg.WebAppURL + "/tekron/login?email=" + url.QueryEscape(ext)
	if body := waitSent(ext); !strings.Contains(body, link) || !strings.Contains(body, "Hi Ext Student") {
		t.Fatalf("welcome body = %q", body)
	}
	waitSent(other)

	if got = importOK("re-import", tokPlatform, evImport, csv); got.Added != 0 || got.EmailsQueued != 0 || got.Duplicates != 3 {
		t.Fatalf("re-import summary = %+v", got)
	}
	exec(`UPDATE tekron_email_logs SET status = 'failed', error_message = 'boom' WHERE recipient_email = $1`, other)
	if got = importOK("re-import failed", tokPlatform, evImport, csv); got.Added != 0 || got.EmailsQueued != 1 {
		t.Fatalf("re-import after failure = %+v", got)
	}
	waitSent(other)

	// Drafts are hidden.
	rec := doTekron(router, tekronReq{method: http.MethodGet, path: "/events"})
	wantStatus(t, "list events", rec, http.StatusOK)
	if !strings.Contains(rec.Body.String(), evDirect.String()) || strings.Contains(rec.Body.String(), evDraft.String()) {
		t.Fatalf("student event list: %s", rec.Body.String())
	}
	wantStatus(t, "missing platform header", doTekron(router, tekronReq{method: http.MethodGet, path: "/events", noPlatform: true}), http.StatusBadRequest)

	// Sign-in.
	requestLink := func(email string) *httptest.ResponseRecorder {
		return doTekron(router, tekronReq{method: http.MethodPost, path: "/auth/request-link", body: `{"email":"` + email + `"}`})
	}
	wantStatus(t, "request link", requestLink(ext), http.StatusNoContent)
	token := sink.signInToken(t, ext)
	wantStatus(t, "link token as session", doTekron(router, tekronReq{method: http.MethodGet, path: "/me",
		cookie: &http.Cookie{Name: "tekron_session", Value: token}}), http.StatusUnauthorized)
	verify := tekronReq{method: http.MethodPost, path: "/auth/verify", body: `{"token":"` + token + `"}`}
	rec = doTekron(router, verify)
	wantStatus(t, "verify", rec, http.StatusNoContent)
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "tekron_session" || !cookies[0].HttpOnly ||
		cookies[0].SameSite != http.SameSiteStrictMode || cookies[0].Value == "" {
		t.Fatalf("session cookie = %v", cookies)
	}
	session := cookies[0]
	wantStatus(t, "verify replay", doTekron(router, verify), http.StatusUnauthorized)
	wantStatus(t, "student cookie on admin route", doTekron(router, tekronReq{method: http.MethodGet, path: "/admin/events", cookie: session}), http.StatusUnauthorized)

	me := func() (out tekronMe) {
		t.Helper()
		rec := doTekron(router, tekronReq{method: http.MethodGet, path: "/me", cookie: session})
		wantStatus(t, "me", rec, http.StatusOK)
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	first := me()
	if first.Email != ext || str(first.Profile.Name) != "Ext Student" || str(first.Profile.College) != "Test College, Pune" ||
		str(first.Profile.Phone) != "+91 98000 00001" || first.Profile.IsOnboarded || len(first.Registrations) != 1 {
		t.Fatalf("prefilled me = %+v", first)
	}

	// Onboarding and direct registration.
	register := func(event uuid.UUID) *httptest.ResponseRecorder {
		return doTekron(router, tekronReq{method: http.MethodPost, path: "/events/" + event.String() + "/register", cookie: session})
	}
	rec = register(evDirect)
	wantStatus(t, "register before onboarding", rec, http.StatusConflict)
	if !strings.Contains(rec.Body.String(), "PROFILE_INCOMPLETE") {
		t.Fatalf("conflict body: %s", rec.Body.String())
	}
	wantStatus(t, "put profile", doTekron(router, tekronReq{method: http.MethodPut, path: "/profile", cookie: session,
		body: `{"name":"Chosen Name","age":20,"gender":"undisclosed","college":"Chosen College","phone":"9811111111","avatar_url":null}`}), http.StatusNoContent)
	wantStatus(t, "register unstop", register(evUnstop), http.StatusNoContent)
	wantStatus(t, "register direct", register(evDirect), http.StatusNoContent)
	wantStatus(t, "register draft", register(evDraft), http.StatusNotFound)
	statuses := func() map[string]string {
		m := map[string]string{}
		for _, r := range me().Registrations {
			m[r.Event.ID] = r.Status + "/" + r.Source
		}
		return m
	}
	if s := statuses(); s[evUnstop.String()] != "interested/direct" || s[evDirect.String()] != "registered/direct" {
		t.Fatalf("direct registrations = %v", s)
	}

	if got = importOK("upgrade import", tokPlatform, evUnstop, header+"CSV Name,"+ext+",9800000009,CSV College,,R9\n"); got.Added != 0 || got.EmailsQueued != 0 {
		t.Fatalf("upgrade import = %+v", got)
	}
	if s := statuses(); s[evUnstop.String()] != "registered/unstop_csv" {
		t.Fatalf("interested was not upgraded: %v", s)
	}
	if p := me().Profile; str(p.Name) != "Chosen Name" || str(p.College) != "Chosen College" || str(p.Phone) != "9811111111" || !p.IsOnboarded {
		t.Fatalf("import overwrote onboarded profile: %+v", p)
	}

	// Logout.
	wantStatus(t, "logout", doTekron(router, tekronReq{method: http.MethodPost, path: "/auth/logout", cookie: session}), http.StatusNoContent)
	wantStatus(t, "me after logout", doTekron(router, tekronReq{method: http.MethodGet, path: "/me", cookie: session}), http.StatusUnauthorized)

	// Pending link cap.
	for i := range 5 {
		wantStatus(t, "link "+string(rune('1'+i)), requestLink(flood), http.StatusNoContent)
	}
	wantStatus(t, "6th link", requestLink(flood), http.StatusTooManyRequests)

	// Dev admin login.
	devLogin := func(h http.Handler, remote string) *httptest.ResponseRecorder {
		return doTekron(h, tekronReq{method: http.MethodPost, path: "/admin/dev-login", remoteAddr: remote})
	}
	devCfg := cfg
	devCfg.NodeEnv = "development"
	wantStatus(t, "dev-login unset", devLogin(newRouter(devCfg), "127.0.0.1:5000"), http.StatusNotFound)
	devCfg.TekronDevAdminID = platformAdmin
	devRouter := newRouter(devCfg)
	wantStatus(t, "dev-login remote client", devLogin(devRouter, "192.0.2.1:5000"), http.StatusNotFound)
	rec = devLogin(devRouter, "127.0.0.1:5000")
	wantStatus(t, "dev-login loopback", rec, http.StatusOK)
	var login struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &login); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, "dev token", doTekron(devRouter, tekronReq{method: http.MethodGet, path: "/admin/events", token: login.AccessToken}), http.StatusOK)

	// The campus sign-in rule is untouched.
	if authSvc.IsAllowedEmail(ext) {
		t.Fatalf("external email %s passes the campus domain rule", ext)
	}
}
