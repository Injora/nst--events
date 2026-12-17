package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestJWTTemporalClaimValidationL6(t *testing.T) {
	t.Parallel()

	secret := "0123456789abcdef0123456789abcdef"
	svc, err := NewJWTService(secret)
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }

	signCustom := func(reg jwt.RegisteredClaims) string {
		tok := jwt.NewWithClaims(jwt.SigningMethodHS256, accessTokenClaims{
			SecVer:           1,
			RegisteredClaims: reg,
		})
		s, sErr := tok.SignedString([]byte(secret))
		if sErr != nil {
			t.Fatalf("SignedString: %v", sErr)
		}
		return s
	}

	uid := uuid.NewString()

	// Valid token passes.
	validTok := signCustom(jwt.RegisteredClaims{
		Issuer:    DefaultJWTIssuer,
		Audience:  jwt.ClaimStrings{DefaultJWTAudience},
		Subject:   uid,
		IssuedAt:  jwt.NewNumericDate(now),
		NotBefore: jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)),
	})
	if _, vErr := svc.Verify(validTok); vErr != nil {
		t.Fatalf("expected valid token to pass, got %v", vErr)
	}

	// Missing iat rejected.
	noIAT := signCustom(jwt.RegisteredClaims{
		Issuer:    DefaultJWTIssuer,
		Audience:  jwt.ClaimStrings{DefaultJWTAudience},
		Subject:   uid,
		ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)),
	})
	if _, vErr := svc.Verify(noIAT); vErr == nil {
		t.Fatal("expected token without iat to be rejected")
	}

	// iat > now + 30s clock skew rejected.
	futureIAT := signCustom(jwt.RegisteredClaims{
		Issuer:    DefaultJWTIssuer,
		Audience:  jwt.ClaimStrings{DefaultJWTAudience},
		Subject:   uid,
		IssuedAt:  jwt.NewNumericDate(now.Add(2 * time.Minute)),
		ExpiresAt: jwt.NewNumericDate(now.Add(17 * time.Minute)),
	})
	if _, vErr := svc.Verify(futureIAT); vErr == nil {
		t.Fatal("expected token with future iat beyond clock skew to be rejected")
	}

	// Excessive lifetime (>15m+30s) rejected.
	longLife := signCustom(jwt.RegisteredClaims{
		Issuer:    DefaultJWTIssuer,
		Audience:  jwt.ClaimStrings{DefaultJWTAudience},
		Subject:   uid,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(2 * time.Hour)),
	})
	if _, vErr := svc.Verify(longLife); vErr == nil {
		t.Fatal("expected token with excessive lifetime to be rejected")
	}

	// nbf > exp rejected.
	badNBF := signCustom(jwt.RegisteredClaims{
		Issuer:    DefaultJWTIssuer,
		Audience:  jwt.ClaimStrings{DefaultJWTAudience},
		Subject:   uid,
		IssuedAt:  jwt.NewNumericDate(now),
		NotBefore: jwt.NewNumericDate(now.Add(20 * time.Minute)),
		ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)),
	})
	if _, vErr := svc.Verify(badNBF); vErr == nil {
		t.Fatal("expected token with nbf > exp to be rejected")
	}
}

func TestGoogleClaimsHardeningL4AndPKCEHelpersM4(t *testing.T) {
	t.Parallel()

	// Valid Google claims pass.
	u, err := ValidateGoogleClaims("sub-1", "https://accounts.google.com", map[string]any{
		"email":          "student@adypu.edu.in",
		"email_verified": true,
		"nonce":          "n1",
		"hd":             "adypu.edu.in",
		"iat":            float64(time.Now().Unix()),
	}, "n1")
	if err != nil || u.HostedDomain != "adypu.edu.in" {
		t.Fatalf("expected valid claims, got %+v, err=%v", u, err)
	}

	// Hosted domain mismatch rejected.
	if _, err := ValidateGoogleClaims("sub-1", "https://accounts.google.com", map[string]any{
		"email":          "student@adypu.edu.in",
		"email_verified": true,
		"hd":             "evil.com",
	}, ""); err == nil {
		t.Fatal("expected hd mismatch to be rejected")
	}

	// Future iat rejected.
	if _, err := ValidateGoogleClaims("sub-1", "https://accounts.google.com", map[string]any{
		"email":          "student@adypu.edu.in",
		"email_verified": true,
		"iat":            float64(time.Now().Add(10 * time.Minute).Unix()),
	}, ""); err == nil {
		t.Fatal("expected future Google iat to be rejected")
	}

	// PKCE S256 challenge validation.
	verifier := "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	challenge := ComputePKCES256Challenge(verifier)
	if !IsValidPKCEChallenge(challenge) {
		t.Fatalf("expected valid PKCE challenge, got %q", challenge)
	}
	if IsValidPKCEChallenge("too-short") {
		t.Fatal("expected short PKCE challenge to be rejected")
	}
}
