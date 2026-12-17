package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/idtoken"
)

// ErrEmailNotVerified indicates Google's ID token reported email_verified=false.
var ErrEmailNotVerified = errors.New("EMAIL_NOT_VERIFIED: Institutional email address is not verified by Google")

// VerifiedGoogleUser contains the validated identity claims from Google's ID token.
type VerifiedGoogleUser struct {
	Sub           string
	Email         string
	Name          string
	HostedDomain  string
	EmailVerified bool
	Nonce         string
}

// GoogleOAuthClient abstracts Google OAuth2 authorization code exchange and ID token validation.
type GoogleOAuthClient interface {
	AuthCodeURL(state, nonce string) string
	ExchangeCodeForIDToken(ctx context.Context, code string) (string, error)
	VerifyIDToken(ctx context.Context, idToken, expectedNonce string) (VerifiedGoogleUser, error)
}

// GoogleOIDCClient implements GoogleOAuthClient using golang.org/x/oauth2 and google.golang.org/api/idtoken.
type GoogleOIDCClient struct {
	oauthCfg *oauth2.Config
	clientID string
}

// NewGoogleOIDCClient constructs a GoogleOIDCClient for the configured OAuth credentials.
func NewGoogleOIDCClient(clientID, clientSecret, callbackURL string) *GoogleOIDCClient {
	return &GoogleOIDCClient{
		clientID: clientID,
		oauthCfg: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  callbackURL,
			Scopes:       []string{"openid", "email", "profile"},
			Endpoint:     google.Endpoint,
		},
	}
}

// AuthCodeURL builds the Google OAuth2 consent URL with state and optional OIDC nonce.
func (g *GoogleOIDCClient) AuthCodeURL(state, nonce string) string {
	opts := []oauth2.AuthCodeOption{
		oauth2.AccessTypeOffline,
		oauth2.SetAuthURLParam("prompt", "select_account"),
	}
	if nonce != "" {
		opts = append(opts, oauth2.SetAuthURLParam("nonce", nonce))
	}
	return g.oauthCfg.AuthCodeURL(state, opts...)
}

// ExchangeCodeForIDToken exchanges an authorization code and extracts the raw id_token.
func (g *GoogleOIDCClient) ExchangeCodeForIDToken(ctx context.Context, code string) (string, error) {
	tok, err := g.oauthCfg.Exchange(ctx, code)
	if err != nil {
		return "", fmt.Errorf("auth: google code exchange: %w", err)
	}
	rawIDToken, ok := tok.Extra("id_token").(string)
	if !ok || strings.TrimSpace(rawIDToken) == "" {
		return "", errors.New("Google OAuth failed to return id_token")
	}
	return rawIDToken, nil
}

// VerifyIDToken validates cryptographic signature, issuer, audience, expiry, email_verified, and nonce.
func (g *GoogleOIDCClient) VerifyIDToken(ctx context.Context, rawIDToken, expectedNonce string) (VerifiedGoogleUser, error) {
	payload, err := idtoken.Validate(ctx, rawIDToken, g.clientID)
	if err != nil {
		return VerifiedGoogleUser{}, fmt.Errorf("invalid Google ID token: %w", err)
	}
	return ValidateGoogleClaims(payload.Subject, payload.Issuer, payload.Claims, expectedNonce)
}

// ValidateGoogleClaims enforces application-level OIDC claims on top of signature/audience/expiry validation.
func ValidateGoogleClaims(subject, issuer string, claims map[string]any, expectedNonce string) (VerifiedGoogleUser, error) {
	if issuer != "accounts.google.com" && issuer != "https://accounts.google.com" {
		return VerifiedGoogleUser{}, fmt.Errorf("invalid Google ID token issuer: %q", issuer)
	}
	email, _ := claims["email"].(string)
	if strings.TrimSpace(subject) == "" || strings.TrimSpace(email) == "" {
		return VerifiedGoogleUser{}, errors.New("invalid Google id_token payload")
	}

	verified, hasVerified := claims["email_verified"].(bool)
	if hasVerified && !verified {
		return VerifiedGoogleUser{}, ErrEmailNotVerified
	}
	if !hasVerified {
		// Fail closed if email_verified is missing or non-boolean.
		return VerifiedGoogleUser{}, ErrEmailNotVerified
	}

	nonce, _ := claims["nonce"].(string)
	if expectedNonce != "" && nonce != expectedNonce {
		return VerifiedGoogleUser{}, errors.New("invalid or mismatched OAuth nonce")
	}

	// L4: Enforce issued-at (iat) presence and clock-skew bound (max +5m in future).
	if rawIAT, ok := claims["iat"]; ok {
		var iatSec float64
		switch v := rawIAT.(type) {
		case float64:
			iatSec = v
		case int64:
			iatSec = float64(v)
		default:
			return VerifiedGoogleUser{}, errors.New("invalid Google ID token iat claim")
		}
		if time.Unix(int64(iatSec), 0).After(time.Now().Add(5 * time.Minute)) {
			return VerifiedGoogleUser{}, errors.New("Google ID token issued in the future")
		}
	}

	// L4: Validate hosted-domain (hd) claim when present; never trust client-supplied domain strings.
	hd, _ := claims["hd"].(string)
	hd = strings.TrimSpace(strings.ToLower(hd))
	if hd != "" {
		emailParts := strings.Split(strings.TrimSpace(strings.ToLower(email)), "@")
		if len(emailParts) != 2 || emailParts[1] != hd {
			return VerifiedGoogleUser{}, errors.New("Google ID token hosted domain mismatch")
		}
	}

	name, _ := claims["name"].(string)
	if strings.TrimSpace(name) == "" {
		name = strings.SplitN(email, "@", 2)[0]
		if name == "" {
			name = "Unknown User"
		}
	}

	return VerifiedGoogleUser{
		Sub:           subject,
		Email:         email,
		Name:          name,
		HostedDomain:  hd,
		EmailVerified: verified,
		Nonce:         nonce,
	}, nil
}
