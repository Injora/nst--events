// Package auth implements JWT issuance/verification, Google OAuth/OIDC validation,
// refresh token rotation, mobile auth codes, and auth telemetry for NST-Events.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"sync/atomic"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	// AccessTokenTTLSeconds matches Node's 15-minute access JWT TTL.
	AccessTokenTTLSeconds = 900
	// RefreshTokenTTL matches Node's 30-day refresh token TTL.
	RefreshTokenTTL = 30 * 24 * time.Hour
	// DefaultJWTIssuer is the canonical iss claim for NST-Events access tokens.
	DefaultJWTIssuer = "nst-events-api"
	// DefaultJWTAudience is the canonical aud claim for NST-Events access tokens.
	DefaultJWTAudience = "nst-events-clients"
)

var (
	// ErrInvalidToken indicates a malformed, expired, or unverified JWT.
	ErrInvalidToken = errors.New("auth: invalid or expired access token")
)

// Claims represents the verified access JWT payload matching Node's { sub, secVer }.
type Claims struct {
	UserID          uuid.UUID
	SecurityVersion int32
	ExpiresAt       time.Time
	IssuedAt        time.Time
}

type accessTokenClaims struct {
	SecVer int32 `json:"secVer"`
	jwt.RegisteredClaims
}

// JWTConfig configures issuer/audience enforcement on JWTService.
type JWTConfig struct {
	Issuer                string
	Audience              string
	AllowLegacyIssuerless bool
	LegacyIssuerlessUntil *time.Time
}

// JWTService signs and verifies HS256 access tokens.
type JWTService struct {
	secret                []byte
	issuer                string
	audience              string
	allowLegacyIssuerless bool
	legacyIssuerlessUntil *time.Time
	now                   func() time.Time
	verifyCount           atomic.Int64
}

type verifiedClaimsContextKey struct{}

type verifiedClaimsEntry struct {
	rawToken string
	claims   Claims
}

// WithVerifiedClaims attaches already-verified JWT claims for rawToken to ctx.
// Only trusted in-process middleware that just verified rawToken should call this.
func WithVerifiedClaims(ctx context.Context, rawToken string, claims Claims) context.Context {
	if rawToken == "" || claims.UserID == uuid.Nil {
		return ctx
	}
	return context.WithValue(ctx, verifiedClaimsContextKey{}, verifiedClaimsEntry{
		rawToken: rawToken,
		claims:   claims,
	})
}

func verifiedClaimsFromContext(ctx context.Context, rawToken string) (Claims, bool) {
	if ctx == nil || rawToken == "" {
		return Claims{}, false
	}
	entry, ok := ctx.Value(verifiedClaimsContextKey{}).(verifiedClaimsEntry)
	if !ok || entry.rawToken != rawToken || entry.claims.UserID == uuid.Nil {
		return Claims{}, false
	}
	return entry.claims, true
}

// VerifyCalls returns how many times Verify has executed (used by tests to confirm single-pass verification).
func (s *JWTService) VerifyCalls() int64 {
	return s.verifyCount.Load()
}

// NewJWTService creates a JWTService with the provided HMAC secret and default iss/aud policy
// (transition-compatible: signs iss/aud and accepts legacy issuerless tokens until disabled).
func NewJWTService(secret string) (*JWTService, error) {
	return NewJWTServiceWithConfig(secret, JWTConfig{
		Issuer:                DefaultJWTIssuer,
		Audience:              DefaultJWTAudience,
		AllowLegacyIssuerless: true,
	})
}

// NewJWTServiceWithConfig creates a JWTService with explicit iss/aud policy.
func NewJWTServiceWithConfig(secret string, cfg JWTConfig) (*JWTService, error) {
	if len(secret) < 32 {
		return nil, errors.New("auth: JWT secret must be at least 32 characters")
	}
	issuer := cfg.Issuer
	if issuer == "" {
		issuer = DefaultJWTIssuer
	}
	audience := cfg.Audience
	if audience == "" {
		audience = DefaultJWTAudience
	}
	var untilCopy *time.Time
	if cfg.LegacyIssuerlessUntil != nil {
		u := cfg.LegacyIssuerlessUntil.UTC()
		untilCopy = &u
	}
	return &JWTService{
		secret:                []byte(secret),
		issuer:                issuer,
		audience:              audience,
		allowLegacyIssuerless: cfg.AllowLegacyIssuerless,
		legacyIssuerlessUntil: untilCopy,
		now:                   time.Now,
	}, nil
}

// Sign issues an HS256 access JWT for userID and secVer with a 15-minute TTL.
func (s *JWTService) Sign(userID uuid.UUID, secVer int32) (string, error) {
	if userID == uuid.Nil {
		return "", errors.New("auth: userID is required")
	}
	now := s.now().UTC()
	claims := accessTokenClaims{
		SecVer: secVer,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.issuer,
			Audience:  jwt.ClaimStrings{s.audience},
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(AccessTokenTTLSeconds * time.Second)),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("auth: sign jwt: %w", err)
	}
	return signed, nil
}

// Verify validates the JWT signature (HS256 only), expiration, subject UUID, and secVer.
func (s *JWTService) Verify(tokenString string) (Claims, error) {
	if tokenString == "" {
		return Claims{}, ErrInvalidToken
	}
	s.verifyCount.Add(1)
	var parsed accessTokenClaims
	tok, err := jwt.ParseWithClaims(
		tokenString,
		&parsed,
		func(t *jwt.Token) (any, error) {
			if t.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return s.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithLeeway(30*time.Second),
		jwt.WithTimeFunc(s.now),
	)
	if err != nil || !tok.Valid {
		return Claims{}, ErrInvalidToken
	}
	isLegacyIssuerless := parsed.Issuer == "" && len(parsed.Audience) == 0
	allowLegacy := s.allowLegacyIssuerless && (s.legacyIssuerlessUntil == nil || !s.now().UTC().After(*s.legacyIssuerlessUntil))
	if !allowLegacy || !isLegacyIssuerless {
		if parsed.Issuer != s.issuer || !slices.Contains(parsed.Audience, s.audience) {
			return Claims{}, ErrInvalidToken
		}
	}
	uid, err := uuid.Parse(parsed.Subject)
	if err != nil || uid == uuid.Nil {
		return Claims{}, ErrInvalidToken
	}
	if parsed.ExpiresAt == nil || parsed.IssuedAt == nil {
		return Claims{}, ErrInvalidToken
	}
	exp := parsed.ExpiresAt.Time
	iat := parsed.IssuedAt.Time
	const maxClockSkew = 30 * time.Second
	const maxLifetime = time.Duration(AccessTokenTTLSeconds)*time.Second + maxClockSkew
	now := s.now().UTC()
	if iat.After(now.Add(maxClockSkew)) || !exp.After(iat) || exp.Sub(iat) > maxLifetime {
		return Claims{}, ErrInvalidToken
	}
	if parsed.NotBefore != nil {
		nbf := parsed.NotBefore.Time
		if nbf.After(exp) || nbf.Before(iat.Add(-maxClockSkew)) {
			return Claims{}, ErrInvalidToken
		}
	}
	return Claims{
		UserID:          uid,
		SecurityVersion: parsed.SecVer,
		ExpiresAt:       exp,
		IssuedAt:        iat,
	}, nil
}

// GenerateOpaqueToken generates a cryptographically random 32-byte hex token (64 chars).
func GenerateOpaqueToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("auth: generate random token: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// GenerateRandomHex generates n cryptographically random bytes encoded as hex.
func GenerateRandomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("auth: generate random hex: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// HashToken computes the SHA-256 hex digest of an opaque refresh token.
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
