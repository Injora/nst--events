package attendance

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestQRProtocolCrossLanguageNodeVectors(t *testing.T) {
	sid := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	secret := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	now := time.Unix(1766000010, 0).UTC() // epoch = 58866667

	// Vectors generated directly by Node.js crypto.createHmac("sha256", secret).
	const (
		nodeCurr = "v1:11111111-2222-3333-4444-555555555555:P2uo6tM_Eda0E4Ng"
		nodePrev = "v1:11111111-2222-3333-4444-555555555555:oJ4eQYE37BZvOy9g"
		nodeNext = "v1:11111111-2222-3333-4444-555555555555:ZY5ntiOLexYQ-6zS"
	)

	payload, expiresAt := GenerateQRPayload(sid, secret, now, 30)
	if payload != nodeCurr {
		t.Fatalf("Go GenerateQRPayload = %q, want Node vector %q", payload, nodeCurr)
	}
	wantExp := time.Unix(58866668*30, 0).UTC()
	if !expiresAt.Equal(wantExp) {
		t.Fatalf("expiresAt = %v, want %v", expiresAt, wantExp)
	}

	// DEC-04: Accept [currentEpoch, currentEpoch - 1]; reject futureEpoch (+1) and expired (-2).
	if !VerifyQRPayload(sid, nodeCurr, secret, now, 30) {
		t.Fatalf("expected current epoch vector to verify")
	}
	if !VerifyQRPayload(sid, nodePrev, secret, now, 30) {
		t.Fatalf("expected previous epoch (-1) vector to verify")
	}
	if VerifyQRPayload(sid, nodeNext, secret, now, 30) {
		t.Fatalf("expected future epoch (+1) vector to be rejected per DEC-04")
	}
	if VerifyQRPayload(sid, nodeCurr, secret, now.Add(60*time.Second), 30) {
		t.Fatalf("expected expired (-2) epoch vector to be rejected")
	}
}

func TestQRProtocolBoundariesAndMalformedPayloads(t *testing.T) {
	sid := uuid.New()
	otherSID := uuid.New()
	secret := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

	// Boundary: 29s vs 30s (next window).
	t29 := time.Unix(1766000009, 0).UTC()
	t30 := time.Unix(1766000010, 0).UTC()
	payloadAt29, _ := GenerateQRPayload(sid, secret, t29, 30)
	if !VerifyQRPayload(sid, payloadAt29, secret, t30, 30) {
		t.Fatalf("expected token from t=29s to remain valid at t=30s (epoch - 1)")
	}

	// Cross-instance verification with independent clock.
	instA := NewHandler(nil, nil, 30)
	instB := NewHandler(nil, nil, 30)
	instA.clock = func() time.Time { return t29 }
	instB.clock = func() time.Time { return t30 }
	pA, _ := GenerateQRPayload(sid, secret, instA.clock(), instA.totpWindowSeconds)
	if !VerifyQRPayload(sid, pA, secret, instB.clock(), instB.totpWindowSeconds) {
		t.Fatalf("expected cross-instance verification within [0, -1] to succeed")
	}

	// Wrong session, empty secret, malformed payloads.
	for _, bad := range []string{
		"",
		"v1:" + otherSID.String() + ":1234567890123456",
		"v2:" + sid.String() + ":1234567890123456",
		"v1:" + sid.String(),
		"v1:" + sid.String() + ":short",
		"v1:" + sid.String() + ":1234567890123456:extra",
	} {
		if VerifyQRPayload(sid, bad, secret, t29, 30) {
			t.Fatalf("expected malformed/wrong-session payload %q to be rejected", bad)
		}
	}
	if VerifyQRPayload(sid, payloadAt29, "", t29, 30) {
		t.Fatalf("expected empty secret to be rejected")
	}
}

func TestSyncOfflineDisabledBeforeDB(t *testing.T) {
	h := NewHandler(nil, nil, 30) // nil pool proves no DB connection or RPC is attempted
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/v1/attendance/sync-offline", nil)
	rec := httptest.NewRecorder()
	h.syncOfflineDisabled(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestSanitizeCSVCell(t *testing.T) {
	if got := sanitizeCSVCell("=CMD()"); got != "'=CMD()" {
		t.Fatalf("expected formula prefix neutralization, got %q", got)
	}
	if got := sanitizeCSVCell("Alice"); got != "Alice" {
		t.Fatalf("unexpected change for safe string: %q", got)
	}
	for _, payload := range []string{"+1+1", "-1+1", "@SUM(1)", "\t=1", "\r+1", "\n-1", "  =CMD()", "＝CMD()", "＋1", "－1", "＠A1", "−1"} {
		if got := sanitizeCSVCell(payload); got != "'"+payload {
			t.Fatalf("expected %q to be neutralized, got %q", payload, got)
		}
	}
	if got := sanitizeCSVCell("student@adypu.edu.in"); got != "student@adypu.edu.in" {
		t.Fatalf("unexpected change for normal email: %q", got)
	}
}

func BenchmarkGenerateQRPayload(b *testing.B) {
	sid := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	secret := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	now := time.Unix(1700000000, 0).UTC()
	b.ReportAllocs()
	for b.Loop() {
		_, _ = GenerateQRPayload(sid, secret, now, 30)
	}
}

func BenchmarkVerifyQRPayload(b *testing.B) {
	sid := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	secret := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	now := time.Unix(1700000000, 0).UTC()
	payload, _ := GenerateQRPayload(sid, secret, now, 30)
	b.ReportAllocs()
	for b.Loop() {
		if !VerifyQRPayload(sid, payload, secret, now, 30) {
			b.Fatal("expected valid QR payload")
		}
	}
}
