package tekron

import (
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"net"
	"net/mail"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/nst-sdc/nst--events/services/backend/internal/config"
)

func TestParseRegistrationsSampleFile(t *testing.T) {
	f, err := os.Open("../../../../../docs/tekron/sample-unstop-registrations.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	got, err := parseRegistrations(f)
	if err != nil {
		t.Fatal(err)
	}
	if got.total != 7 || len(got.rows) != 5 || got.repeated != 1 || !slices.Equal(got.invalidLines, []int{8}) {
		t.Fatalf("total=%d unique=%d repeated=%d invalid=%v", got.total, len(got.rows), got.repeated, got.invalidLines)
	}
	want := importRow{
		email: "kabir.shaikh@example.org", name: "Kabir Shaikh", phone: "9800000003",
		college: "MIT World Peace University, Pune", team: "Chrono Crew", regID: "UNS-30002",
	}
	if got.rows[2] != want {
		t.Fatalf("row 3 = %+v, want %+v", got.rows[2], want)
	}
}

func TestParseRegistrationsHeaders(t *testing.T) {
	want := importRow{email: "a@example.com", name: "A", phone: "9800000001", college: "C", team: "T", regID: "R1"}
	for name, csv := range map[string]string{
		"BOM":           "\ufeffEmail,Name,Phone,College,Team Name,Registration ID\na@example.com,A,9800000001,C,T,R1\n",
		"BOM and quote": "\ufeff\"Email\",\"Name\",\"Phone\",\"College\",\"Team Name\",\"Registration ID\"\na@example.com,A,9800000001,C,T,R1\n",
		"aliases":       "E-mail ID,Full Name,Mobile Number,Institute Name,TEAM,Reference ID\n A@Example.com ,A,9800000001,C,T,R1\n",
		"snake case":    "participant_email,participant_name,contact_number,college_name,team_name,unstop_registration_id\na@example.com,A,9800000001,C,T,R1\n",
	} {
		t.Run(name, func(t *testing.T) {
			got, err := parseRegistrations(strings.NewReader(csv))
			if err != nil {
				t.Fatal(err)
			}
			if len(got.rows) != 1 || got.rows[0] != want {
				t.Fatalf("rows = %+v", got.rows)
			}
		})
	}

	for name, csv := range map[string]string{"no email column": "Name,Phone\nA,1\n", "empty file": ""} {
		if _, err := parseRegistrations(strings.NewReader(csv)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got, ok := normalizeEmail("  Kabir.Shaikh@Example.ORG "); !ok || got != "kabir.shaikh@example.org" {
		t.Fatalf("got %q %v", got, ok)
	}
	for _, bad := range []string{
		"", "not-an-email", "a@localhost", "Name <a@example.com>", "<a@example.com>", "a b@example.com",
		"a@example.com,b@example.com", "a@example.com\r\nBcc: x@example.com", `"a b"@example.com`,
		strings.Repeat("a", 250) + "@example.com",
	} {
		if _, ok := normalizeEmail(bad); ok {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestProfileInputValidate(t *testing.T) {
	valid := func() profileInput {
		return profileInput{Name: " Aarav ", Age: 19, Gender: "male", College: " PICT ", Phone: "+91 (980) 00-00001"}
	}
	p := valid()
	if err := p.validate(); err != nil {
		t.Fatal(err)
	}
	if p.Name != "Aarav" || p.College != "PICT" || p.Phone != "+919800000001" {
		t.Fatalf("not normalized: %+v", p)
	}
	for name, mutate := range map[string]func(*profileInput){
		"blank name":    func(p *profileInput) { p.Name = "  " },
		"long name":     func(p *profileInput) { p.Name = strings.Repeat("x", 121) },
		"young":         func(p *profileInput) { p.Age = 9 },
		"old":           func(p *profileInput) { p.Age = 101 },
		"gender":        func(p *profileInput) { p.Gender = "other" },
		"blank college": func(p *profileInput) { p.College = "" },
		"short phone":   func(p *profileInput) { p.Phone = "12345" },
		"letters phone": func(p *profileInput) { p.Phone = "98000abc01" },
	} {
		bad := valid()
		mutate(&bad)
		if bad.validate() == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestProfileInputAvatar(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\n0000")
	dataURL := func(mediaType string, b []byte) string {
		return "data:" + mediaType + ";base64," + base64.StdEncoding.EncodeToString(b)
	}
	cases := []struct {
		name, avatar string
		ok           bool
	}{
		{"blank clears", "   ", true},
		{"https link", "https://example.com/a.png", true},
		{"png upload", dataURL("image/png", png), true},
		{"html posing as png", dataURL("image/png", []byte("<html><script>alert(1)</script>")), false},
		{"svg type", dataURL("image/svg+xml", []byte("<svg/>")), false},
		{"text/html type", dataURL("text/html", png), false},
		{"bad base64", "data:image/png;base64,!!!", false},
		{"oversize", dataURL("image/png", append(png, make([]byte, maxAvatarBytes)...)), false},
		{"http link", "http://example.com/a.png", false},
		{"javascript link", "javascript:alert(1)", false},
		{"javascript with comma", "javascript:alert(1,2)", false},
		{"no host", "https:///a.png", false},
		{"long link", "https://example.com/" + strings.Repeat("a", 2048), false},
	}
	for _, tc := range cases {
		p := profileInput{Name: "A", Age: 19, Gender: "female", College: "C", Phone: "9800000001", AvatarURL: &tc.avatar}
		if err := p.validate(); (err == nil) != tc.ok {
			t.Errorf("%s: ok=%v err=%v", tc.name, tc.ok, err)
		}
		if tc.name == "blank clears" && p.AvatarURL != nil {
			t.Errorf("blank avatar was not cleared")
		}
	}
}

func TestRenderEscapesHTMLOnly(t *testing.T) {
	const name = `<b>"Eve" & co</b>`
	text, htmlBody, err := render("tekron_welcome", map[string]string{"{{name}}": name, "{{onboarding_link}}": "http://x/l"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, name) {
		t.Errorf("text body altered the name: %s", text)
	}
	if strings.Contains(htmlBody, "<b>") || !strings.Contains(htmlBody, "&lt;b&gt;") {
		t.Errorf("HTML body did not escape the name: %s", htmlBody)
	}
	if strings.Contains(text+htmlBody, "{{") {
		t.Errorf("unfilled placeholder")
	}
}

func testMailer(nodeEnv, addr string, console io.Writer) *Mailer {
	m := NewMailer(nil, config.Config{
		NodeEnv:  nodeEnv,
		SMTPAddr: addr,
		SMTPFrom: &mail.Address{Name: "Tekron 3.0", Address: "tekron@localhost"},
	}, slog.Default())
	m.console = console
	return m
}

func TestBuildMessageParses(t *testing.T) {
	const text, htmlBody = "Hi Zoë — welcome\r\nlink=a", "<p>Hi Zoë</p>"
	raw, err := testMailer("test", "", io.Discard).buildMessage("a@example.com", "Subject line", text, htmlBody)
	if err != nil {
		t.Fatal(err)
	}
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if to, err := msg.Header.AddressList("To"); err != nil || len(to) != 1 || to[0].Address != "a@example.com" {
		t.Fatalf("To: %v %v", to, err)
	}
	if from, err := msg.Header.AddressList("From"); err != nil || from[0].Address != "tekron@localhost" {
		t.Fatalf("From: %v %v", from, err)
	}
	if _, err := msg.Header.Date(); err != nil || msg.Header.Get("Subject") != "Subject line" {
		t.Fatalf("Date/Subject: %v %q", err, msg.Header.Get("Subject"))
	}
	mediaType, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/alternative" {
		t.Fatalf("content type %q: %v", mediaType, err)
	}
	mr := multipart.NewReader(msg.Body, params["boundary"])
	for _, want := range []string{text, htmlBody} {
		part, err := mr.NextPart() // decodes quoted-printable
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(part)
		if err != nil || string(body) != want {
			t.Fatalf("part = %q (%v), want %q", body, err, want)
		}
	}
}

func TestSendTemplateWithoutSMTP(t *testing.T) {
	l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closed := l.Addr().String()
	_ = l.Close()

	const link = "http://localhost:3000/tekron/login#token=secret-token"
	vars := map[string]string{"{{sign_in_link}}": link}
	for _, addr := range []string{closed, ""} {
		var dev bytes.Buffer
		if _, err := testMailer("development", addr, &dev).sendTemplate(context.Background(), "tekron_sign_in", "a@example.com", signInSubject, vars); err != nil {
			t.Fatalf("development addr=%q: %v", addr, err)
		}
		if !strings.Contains(dev.String(), link) || !strings.Contains(dev.String(), "a@example.com") {
			t.Fatalf("development addr=%q console = %q", addr, dev.String())
		}

		var prod bytes.Buffer
		if _, err := testMailer("production", addr, &prod).sendTemplate(context.Background(), "tekron_sign_in", "a@example.com", signInSubject, vars); err == nil {
			t.Fatalf("production addr=%q: expected an error", addr)
		}
		if prod.Len() != 0 {
			t.Fatalf("production printed a sign-in link: %q", prod.String())
		}
	}
}
