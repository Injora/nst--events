package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/nst-sdc/nst--events/services/backend/internal/config"
)

func TestJWTServiceSignAndVerify(t *testing.T) {
	svc, err := NewJWTService("12345678901234567890123456789012")
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}
	uid := uuid.New()
	tok, err := svc.Sign(uid, 7)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	claims, err := svc.Verify(tok)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if claims.UserID != uid || claims.SecurityVersion != 7 {
		t.Fatalf("unexpected claims: %+v", claims)
	}

	// Wrong secret rejected
	other, _ := NewJWTService("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	if _, err := other.Verify(tok); err == nil {
		t.Fatal("expected error for wrong signature")
	}

	// alg=none rejected
	noneTok := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{
		"sub":    uid.String(),
		"secVer": 7,
		"exp":    time.Now().Add(10 * time.Minute).Unix(),
	})
	noneStr, _ := noneTok.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if _, err := svc.Verify(noneStr); err == nil {
		t.Fatal("expected error for alg=none token")
	}

	// Expired token rejected
	svc.now = func() time.Time { return time.Now().Add(-20 * time.Minute) }
	expTok, _ := svc.Sign(uid, 1)
	svc.now = time.Now
	if _, err := svc.Verify(expTok); err == nil {
		t.Fatal("expected error for expired token")
	}
}

func TestCookieSignAndSecurityFlags(t *testing.T) {
	cc := CookieConfig{Secret: "12345678901234567890123456789012", AllowInsecure: false}
	signed := cc.SignCookieValue("abc:web")
	val, ok := cc.UnsignCookieValue(signed)
	if !ok || val != "abc:web" {
		t.Fatalf("UnsignCookieValue failed: ok=%v val=%q", ok, val)
	}
	if _, ok := cc.UnsignCookieValue(signed + "tamper"); ok {
		t.Fatal("expected tampered cookie to fail")
	}
	if _, ok := cc.UnsignCookieValue("unsigned"); ok {
		t.Fatal("expected unsigned cookie to fail")
	}

	rc := cc.NewRefreshTokenCookie("tok")
	if !rc.HttpOnly || !rc.Secure || rc.Path != "/auth" || rc.SameSite != 3 { // http.SameSiteStrictMode == 3
		t.Fatalf("unexpected refresh cookie attrs: %+v", rc)
	}
	oc := cc.NewOAuthStateCookie(OAuthStateCookieName, "s")
	if !oc.HttpOnly || !oc.Secure || oc.Path != "/auth" || oc.SameSite != 2 { // http.SameSiteLaxMode == 2
		t.Fatalf("unexpected oauth cookie attrs: %+v", oc)
	}
	uc := cc.NewUserRoleCookie("FACULTY_MENTOR")
	if uc.HttpOnly || !uc.Secure || uc.Path != "/" || uc.SameSite != 2 {
		t.Fatalf("unexpected user_role cookie attrs: %+v", uc)
	}
}

func TestValidateGoogleClaims(t *testing.T) {
	validClaims := map[string]any{
		"email":          "student@adypu.edu.in",
		"email_verified": true,
		"name":           "Student One",
		"nonce":          "nonce-123",
	}
	u, err := ValidateGoogleClaims("sub-1", "https://accounts.google.com", validClaims, "nonce-123")
	if err != nil || u.Email != "student@adypu.edu.in" {
		t.Fatalf("expected valid claims, got %+v, err=%v", u, err)
	}

	if _, err := ValidateGoogleClaims("sub-1", "https://evil.example", validClaims, "nonce-123"); err == nil {
		t.Fatal("expected invalid issuer error")
	}
	unverified := map[string]any{"email": "a@adypu.edu.in", "email_verified": false, "nonce": "nonce-123"}
	if _, err := ValidateGoogleClaims("sub-1", "accounts.google.com", unverified, "nonce-123"); err == nil {
		t.Fatal("expected email_verified=false error")
	}
	if _, err := ValidateGoogleClaims("sub-1", "accounts.google.com", validClaims, "wrong-nonce"); err == nil {
		t.Fatal("expected nonce mismatch error")
	}
}

func TestEmailDomainAndAdypuParser(t *testing.T) {
	svc := NewService(config.Config{
		AllowedEmailDomains:      []string{"adypu.edu.in", "newtonschool.co"},
		EnableStoreReviewerLogin: false,
	}, nil, nil, nil, nil, nil)

	if !svc.IsAllowedEmail("E25B001@adypu.edu.in") || !svc.IsAllowedEmail("mentor@newtonschool.co") {
		t.Fatal("expected institutional domains to be allowed")
	}
	if svc.IsAllowedEmail("hacker@gmail.com") {
		t.Fatal("expected gmail.com to be rejected")
	}
	if svc.IsAllowedEmail("nstevents.reviewer@gmail.com") {
		t.Fatal("expected reviewer email to be rejected when flag is false")
	}

	svc.cfg.EnableStoreReviewerLogin = true
	if !svc.IsAllowedEmail("nstevents.reviewer@gmail.com") {
		t.Fatal("expected reviewer email to be allowed when flag is true")
	}

	sig, ok := ParseAdypuEmail("e25b070564@adypu.edu.in")
	if !ok || sig.Prefix != "e" || sig.AdmissionYear != 2025 {
		t.Fatalf("unexpected ParseAdypuEmail result: %+v ok=%v", sig, ok)
	}
	if _, ok := ParseAdypuEmail("random@adypu.edu.in"); ok {
		t.Fatal("expected non-matching adypu format to return false")
	}
}

func TestTelemetryClassification(t *testing.T) {
	tl := NewTelemetryLogger(nil, "pepper-123", "103.21.124.0/24", nil)
	if NormalizeIP("::ffff:103.21.124.5") != "103.21.124.5" {
		t.Fatal("expected IPv4-mapped IPv6 normalization")
	}
	if tl.ClassifyNetwork("::ffff:103.21.124.5") != "campus" {
		t.Fatal("expected campus CIDR match")
	}
	if tl.ClassifyNetwork("8.8.8.8") != "off_campus" {
		t.Fatal("expected off_campus classification")
	}
	if tl.HashIP("103.21.124.5") == "103.21.124.5" {
		t.Fatal("expected hashed IP")
	}
}

func TestSinglePassJWTVerification(t *testing.T) {
	svc, err := NewJWTService("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}
	uid := uuid.MustParse("33333333-3333-4333-8333-333333333333")
	tok, err := svc.Sign(uid, 2)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	claims, err := svc.Verify(tok)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if svc.VerifyCalls() != 1 {
		t.Fatalf("expected VerifyCalls() = 1, got %d", svc.VerifyCalls())
	}

	// Authenticate with matching pre-verified claims in context does NOT call Verify again.
	authSvc := NewService(config.Config{}, nil, svc, nil, nil, nil)
	ctxWithClaims := WithVerifiedClaims(t.Context(), tok, claims)
	_, authErr := authSvc.Authenticate(ctxWithClaims, tok)
	// authSvc has nil pool so it returns "Authentication database unavailable", proving it reached pool check without re-verifying JWT.
	if authErr == nil || authErr.Error() != "Authentication database unavailable" {
		t.Fatalf("expected database unavailable error after single-pass claim reuse, got: %v", authErr)
	}
	if svc.VerifyCalls() != 1 {
		t.Fatalf("expected VerifyCalls() to remain 1 when context claims match rawToken, got %d", svc.VerifyCalls())
	}

	// Mismatched rawToken MUST NOT reuse context claims and must fail verification.
	_, mismatchErr := authSvc.Authenticate(ctxWithClaims, tok+"tampered")
	if mismatchErr == nil || mismatchErr.Error() != "Invalid or expired access token" {
		t.Fatalf("expected invalid token error for tampered token, got: %v", mismatchErr)
	}
	if svc.VerifyCalls() != 2 {
		t.Fatalf("expected VerifyCalls() = 2 after tampered token fallback, got %d", svc.VerifyCalls())
	}
}

func BenchmarkJWTVerify(b *testing.B) {
	svc, err := NewJWTService("0123456789abcdef0123456789abcdef")
	if err != nil {
		b.Fatalf("NewJWTService: %v", err)
	}
	uid := uuid.MustParse("22222222-2222-4222-8222-222222222222")
	tok, err := svc.Sign(uid, 1)
	if err != nil {
		b.Fatalf("Sign: %v", err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := svc.Verify(tok); err != nil {
			b.Fatalf("Verify: %v", err)
		}
	}
}

func signCustomClaimsToken(t *testing.T, secret string, iss string, aud jwt.ClaimStrings, uid uuid.UUID) string {
	t.Helper()
	now := time.Now().UTC()
	claims := accessTokenClaims{
		SecVer: 1,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    iss,
			Audience:  aud,
			Subject:   uid.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)),
		},
	}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("SignedString: %v", err)
	}
	return tok
}

func TestJWTIssuerAudiencePolicy(t *testing.T) {
	t.Parallel()
	const secret = "0123456789abcdef0123456789abcdef"
	uid := uuid.MustParse("44444444-4444-4444-8444-444444444444")

	strictSvc, err := NewJWTServiceWithConfig(secret, JWTConfig{
		Issuer:                DefaultJWTIssuer,
		Audience:              DefaultJWTAudience,
		AllowLegacyIssuerless: false,
	})
	if err != nil {
		t.Fatalf("NewJWTServiceWithConfig strict: %v", err)
	}

	transitionSvc, err := NewJWTServiceWithConfig(secret, JWTConfig{
		Issuer:                DefaultJWTIssuer,
		Audience:              DefaultJWTAudience,
		AllowLegacyIssuerless: true,
	})
	if err != nil {
		t.Fatalf("NewJWTServiceWithConfig transition: %v", err)
	}

	signedTok, err := strictSvc.Sign(uid, 3)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	t.Run("signed token includes default iss and aud", func(t *testing.T) {
		var parsed accessTokenClaims
		_, parseErr := jwt.ParseWithClaims(signedTok, &parsed, func(_ *jwt.Token) (any, error) {
			return []byte(secret), nil
		})
		if parseErr != nil {
			t.Fatalf("ParseWithClaims: %v", parseErr)
		}
		if parsed.Issuer != DefaultJWTIssuer {
			t.Fatalf("got iss %q, want %q", parsed.Issuer, DefaultJWTIssuer)
		}
		if len(parsed.Audience) != 1 || parsed.Audience[0] != DefaultJWTAudience {
			t.Fatalf("got aud %v, want [%q]", parsed.Audience, DefaultJWTAudience)
		}
	})

	t.Run("valid iss and aud accepted in strict mode", func(t *testing.T) {
		if _, err := strictSvc.Verify(signedTok); err != nil {
			t.Fatalf("expected strict Verify to pass, got %v", err)
		}
	})

	t.Run("valid iss and aud accepted in transition mode", func(t *testing.T) {
		if _, err := transitionSvc.Verify(signedTok); err != nil {
			t.Fatalf("expected transition Verify to pass, got %v", err)
		}
	})

	t.Run("wrong iss rejected in both modes", func(t *testing.T) {
		tok := signCustomClaimsToken(t, secret, "evil-issuer", jwt.ClaimStrings{DefaultJWTAudience}, uid)
		if _, err := strictSvc.Verify(tok); err == nil {
			t.Fatal("expected strict mode to reject wrong iss")
		}
		if _, err := transitionSvc.Verify(tok); err == nil {
			t.Fatal("expected transition mode to reject wrong iss")
		}
	})

	t.Run("wrong aud rejected in both modes", func(t *testing.T) {
		tok := signCustomClaimsToken(t, secret, DefaultJWTIssuer, jwt.ClaimStrings{"wrong-audience"}, uid)
		if _, err := strictSvc.Verify(tok); err == nil {
			t.Fatal("expected strict mode to reject wrong aud")
		}
		if _, err := transitionSvc.Verify(tok); err == nil {
			t.Fatal("expected transition mode to reject wrong aud")
		}
	})

	t.Run("legacy issuerless token accepted in transition mode", func(t *testing.T) {
		tok := signCustomClaimsToken(t, secret, "", nil, uid)
		if _, err := transitionSvc.Verify(tok); err != nil {
			t.Fatalf("expected transition mode to accept legacy issuerless token, got %v", err)
		}
	})

	t.Run("legacy issuerless token rejected in strict mode", func(t *testing.T) {
		tok := signCustomClaimsToken(t, secret, "", nil, uid)
		if _, err := strictSvc.Verify(tok); err == nil {
			t.Fatal("expected strict mode to reject legacy issuerless token")
		}
	})

	t.Run("partial iss without aud rejected in both modes", func(t *testing.T) {
		tok := signCustomClaimsToken(t, secret, DefaultJWTIssuer, nil, uid)
		if _, err := strictSvc.Verify(tok); err == nil {
			t.Fatal("expected strict mode to reject missing aud")
		}
		if _, err := transitionSvc.Verify(tok); err == nil {
			t.Fatal("expected transition mode to reject partial iss without aud")
		}
	})

	t.Run("custom issuer and audience honored", func(t *testing.T) {
		customSvc, err := NewJWTServiceWithConfig(secret, JWTConfig{
			Issuer:                "custom-issuer",
			Audience:              "custom-aud",
			AllowLegacyIssuerless: false,
		})
		if err != nil {
			t.Fatalf("NewJWTServiceWithConfig custom: %v", err)
		}
		tok, err := customSvc.Sign(uid, 1)
		if err != nil {
			t.Fatalf("Sign custom: %v", err)
		}
		if _, err := customSvc.Verify(tok); err != nil {
			t.Fatalf("Verify custom: %v", err)
		}
		if _, err := strictSvc.Verify(tok); err == nil {
			t.Fatal("expected default strict service to reject custom iss/aud token")
		}
	})

	t.Run("legacy issuerless token expires automatically after LegacyIssuerlessUntil", func(t *testing.T) {
		baseNow := time.Now().UTC()
		until := baseNow.Add(10 * time.Minute)
		windowSvc, err := NewJWTServiceWithConfig(secret, JWTConfig{
			Issuer:                DefaultJWTIssuer,
			Audience:              DefaultJWTAudience,
			AllowLegacyIssuerless: true,
			LegacyIssuerlessUntil: &until,
		})
		if err != nil {
			t.Fatalf("NewJWTServiceWithConfig window: %v", err)
		}
		tok := signCustomClaimsToken(t, secret, "", nil, uid)
		windowSvc.now = func() time.Time { return baseNow.Add(5 * time.Minute) }
		if _, err := windowSvc.Verify(tok); err != nil {
			t.Fatalf("expected legacy token accepted before until, got %v", err)
		}
		windowSvc.now = func() time.Time { return baseNow.Add(11 * time.Minute) }
		if _, err := windowSvc.Verify(tok); err == nil {
			t.Fatal("expected legacy token rejected after LegacyIssuerlessUntil")
		}
	})
}
