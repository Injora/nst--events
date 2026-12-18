package auth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nst-sdc/nst--events/services/backend/internal/config"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
)

const mobileAuthCodeTTL = 60 * time.Second

// ReviewerWhitelistEmails lists store-review exception emails matching @nst/shared.
var ReviewerWhitelistEmails = []string{
	"nstevents.reviewer@gmail.com",
}

// Error represents a domain-level authentication/authorization failure mapped to HTTP status & code.
type Error struct {
	Status  int
	Code    string
	Message string
	Err     error
}

func (e *Error) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Code
}

func (e *Error) Unwrap() error { return e.Err }

func unauthorizedErr(msg string) *Error {
	return &Error{Status: http.StatusUnauthorized, Code: "UNAUTHORIZED", Message: msg}
}

func forbiddenErr(msg string) *Error {
	return &Error{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: msg}
}

// UserSummary is the public user object returned in auth responses.
type UserSummary struct {
	ID         string `json:"id"`
	Email      string `json:"email"`
	FullName   string `json:"full_name"`
	GlobalRole string `json:"global_role"`
}

// TokenResponse mirrors Node's AuthTokenResponse contract.
type TokenResponse struct {
	AccessToken  string       `json:"access_token"`
	ExpiresIn    int          `json:"expires_in"`
	User         *UserSummary `json:"user,omitempty"`
	RefreshToken string       `json:"refreshToken,omitempty"`
}

// Service implements authentication, OAuth/OIDC login, refresh rotation, and mobile auth codes.
type Service struct {
	cfg       config.Config
	pool      *database.AppPool
	jwt       *JWTService
	google    GoogleOAuthClient
	telemetry *TelemetryLogger
	logger    *slog.Logger
	now       func() time.Time
}

// NewService constructs an auth Service with explicit dependencies.
func NewService(
	cfg config.Config,
	pool *database.AppPool,
	jwtSvc *JWTService,
	googleClient GoogleOAuthClient,
	telemetry *TelemetryLogger,
	logger *slog.Logger,
) *Service {
	return &Service{
		cfg:       cfg,
		pool:      pool,
		jwt:       jwtSvc,
		google:    googleClient,
		telemetry: telemetry,
		logger:    logger,
		now:       time.Now,
	}
}

// JWT returns the configured JWTService.
func (s *Service) JWT() *JWTService { return s.jwt }

// Google returns the configured GoogleOAuthClient.
func (s *Service) Google() GoogleOAuthClient { return s.google }

// Telemetry returns the configured TelemetryLogger.
func (s *Service) Telemetry() *TelemetryLogger { return s.telemetry }

// IsReviewerEmail checks whether normalizedEmail is a store-reviewer whitelist account.
func IsReviewerEmail(email string) bool {
	norm := strings.TrimSpace(strings.ToLower(email))
	return slices.Contains(ReviewerWhitelistEmails, norm)
}

// IsAllowedEmail enforces ALLOWED_EMAIL_DOMAINS and optional reviewer exception.
func (s *Service) IsAllowedEmail(email string) bool {
	norm := strings.TrimSpace(strings.ToLower(email))
	parts := strings.Split(norm, "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return false
	}
	if s.cfg.EnableStoreReviewerLogin && IsReviewerEmail(norm) {
		return true
	}
	domain := parts[1]
	for _, allowed := range s.cfg.AllowedEmailDomains {
		if strings.TrimSpace(strings.ToLower(allowed)) == domain {
			return true
		}
	}
	return false
}

// Authenticate validates an access JWT and verifies live securityVersion and deletion state via WithUserContext.
func (s *Service) Authenticate(ctx context.Context, rawToken string) (uuid.UUID, error) {
	claims, ok := verifiedClaimsFromContext(ctx, rawToken)
	if !ok {
		var err error
		claims, err = s.jwt.Verify(rawToken)
		if err != nil {
			return uuid.Nil, unauthorizedErr("Invalid or expired access token")
		}
	}
	if s.pool == nil {
		return uuid.Nil, unauthorizedErr("Authentication database unavailable")
	}

	var user sqlc.GetUserByIDRow
	err := database.WithUserContext(ctx, s.pool, claims.UserID, func(q *sqlc.Queries) error {
		row, qErr := q.GetUserByID(ctx, claims.UserID)
		if qErr != nil {
			return qErr
		}
		user = row
		return nil
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, forbiddenErr("Account deactivated")
		}
		return uuid.Nil, fmt.Errorf("auth: lookup user: %w", err)
	}

	if user.DeletedAt.Valid {
		return uuid.Nil, forbiddenErr("Account deactivated")
	}
	if user.SecurityVersion != claims.SecurityVersion {
		return uuid.Nil, unauthorizedErr("Session revoked due to role or access change")
	}
	return user.ID, nil
}

// LoginWithIDToken validates a Google ID token, enforces email/student rules, upserts the user, and issues tokens.
func (s *Service) LoginWithIDToken(
	ctx context.Context,
	rawIDToken string,
	expectedNonce string,
	ipAddress string,
	userAgent string,
) (TokenResponse, error) {
	if s.google == nil || s.pool == nil {
		return TokenResponse{}, errors.New("auth: service dependencies not initialized")
	}

	gUser, err := s.google.VerifyIDToken(ctx, rawIDToken, expectedNonce)
	if err != nil {
		if errors.Is(err, ErrEmailNotVerified) {
			return TokenResponse{}, forbiddenErr(ErrEmailNotVerified.Error())
		}
		return TokenResponse{}, unauthorizedErr(err.Error())
	}
	if !gUser.EmailVerified {
		return TokenResponse{}, forbiddenErr(ErrEmailNotVerified.Error())
	}

	normalizedEmail := strings.TrimSpace(strings.ToLower(gUser.Email))
	if !s.IsAllowedEmail(normalizedEmail) {
		return TokenResponse{}, forbiddenErr("INSTITUTIONAL_DOMAIN_NOT_ALLOWED")
	}

	parts := strings.Split(normalizedEmail, "@")
	domain := parts[1]
	if domain == "adypu.edu.in" {
		status, err := s.lookupAuthorizedStudent(ctx, normalizedEmail)
		if err != nil {
			return TokenResponse{}, err
		}
		if status != "ACTIVE" {
			return TokenResponse{}, forbiddenErr("STUDENT_ACCESS_NOT_AUTHORIZED")
		}
	}

	upserted, err := s.upsertOAuthUserWithRetry(ctx, gUser.Sub, normalizedEmail, gUser.Name)
	if err != nil {
		return TokenResponse{}, err
	}

	if upserted.GoogleSub != "" && upserted.GoogleSub != gUser.Sub {
		subVal := upserted.GoogleSub
		if !strings.HasPrefix(subVal, "provisioned:") &&
			!strings.HasPrefix(subVal, "pending-oauth-") &&
			!strings.HasPrefix(subVal, "unverified") {
			return TokenResponse{}, forbiddenErr("Email is already linked to another Google account")
		}
	}
	if upserted.DeletedAt.Valid {
		return TokenResponse{}, forbiddenErr("Account deactivated")
	}

	var accessToken, rawRefreshToken string
	err = database.WithUserContext(ctx, s.pool, upserted.ID, func(q *sqlc.Queries) error {
		// Best-effort academic profile inference on first login.
		if _, profErr := q.GetUserAcademicProfileByUserID(ctx, upserted.ID); errors.Is(profErr, pgx.ErrNoRows) {
			if batchID, found, bErr := ResolveAdypuBatchID(ctx, q, upserted.Email); bErr == nil && found {
				if cErr := q.CreateUserAcademicProfileIgnoreConflict(ctx, sqlc.CreateUserAcademicProfileIgnoreConflictParams{
					ID:      uuid.New(),
					UserID:  upserted.ID,
					BatchID: batchID,
				}); cErr != nil && s.logger != nil {
					s.logger.Warn("academic_profile_assign_failed", slog.String("error", cErr.Error()))
				}
			}
		}

		// Best-effort student profile auto-provisioning.
		if upserted.GlobalRole == "STUDENT" {
			if pErr := q.ProvisionStudentProfileRPC(ctx, upserted.ID); pErr != nil && s.logger != nil {
				s.logger.Warn("student_profile_provision_failed", slog.String("error", pErr.Error()))
			}
		}

		tok, sErr := s.jwt.Sign(upserted.ID, upserted.SecurityVersion)
		if sErr != nil {
			return sErr
		}
		ref, rErr := GenerateOpaqueToken()
		if rErr != nil {
			return rErr
		}

		var uaText, ipText pgtype.Text
		if userAgent != "" {
			uaText = pgtype.Text{String: userAgent, Valid: true}
		}
		if ipAddress != "" {
			ipText = pgtype.Text{String: ipAddress, Valid: true}
		}

		if cErr := q.CreateRefreshToken(ctx, sqlc.CreateRefreshTokenParams{
			ID:        uuid.New(),
			UserID:    upserted.ID,
			TokenHash: HashToken(ref),
			FamilyID:  uuid.New(),
			ExpiresAt: s.now().UTC().Add(RefreshTokenTTL),
			UserAgent: uaText,
			IpAddress: ipText,
		}); cErr != nil {
			return cErr
		}

		accessToken = tok
		rawRefreshToken = ref
		return nil
	})
	if err != nil {
		return TokenResponse{}, fmt.Errorf("auth: finalize login: %w", err)
	}

	return TokenResponse{
		AccessToken: accessToken,
		ExpiresIn:   AccessTokenTTLSeconds,
		User: &UserSummary{
			ID:         upserted.ID.String(),
			Email:      upserted.Email,
			FullName:   upserted.FullName,
			GlobalRole: upserted.GlobalRole,
		},
		RefreshToken: rawRefreshToken,
	}, nil
}

// RefreshTokens rotates a refresh token, handling 5s concurrent grace and reuse-detection family revocation.
func (s *Service) RefreshTokens(
	ctx context.Context,
	rawRefreshToken string,
	ipAddress string,
	userAgent string,
) (TokenResponse, error) {
	if strings.TrimSpace(rawRefreshToken) == "" {
		return TokenResponse{}, unauthorizedErr("Missing refresh token")
	}
	if s.pool == nil {
		return TokenResponse{}, errors.New("auth: pool not initialized")
	}

	tokenHash := HashToken(rawRefreshToken)
	now := s.now().UTC()
	var reuseUserID uuid.UUID
	var reuseDetected bool
	var out TokenResponse

	err := database.WithSystemTx(ctx, s.pool, func(tx pgx.Tx, q *sqlc.Queries) error {
		existing, found, lErr := lookupRefreshToken(ctx, tx, tokenHash)
		if lErr != nil {
			return lErr
		}
		if !found {
			return unauthorizedErr("Invalid refresh token")
		}

		// Set transaction-local app.user_id immediately so subsequent RLS queries pass.
		if _, sErr := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", existing.UserID.String()); sErr != nil {
			return fmt.Errorf("auth: set user context in refresh tx: %w", sErr)
		}

		if existing.RevokedAt.Valid {
			delta := now.Sub(existing.RevokedAt.Time)
			if delta <= 5*time.Second {
				return unauthorizedErr("Refresh token already used concurrently")
			}
			if rErr := q.RevokeRefreshTokenFamilyDirect(ctx, sqlc.RevokeRefreshTokenFamilyDirectParams{
				FamilyID:  existing.FamilyID,
				RevokedAt: pgtype.Timestamptz{Time: now, Valid: true},
			}); rErr != nil {
				return rErr
			}
			// L3: Increment security_version atomically on refresh token reuse detection
			// so existing access JWTs and active SSE streams are invalidated immediately.
			if sErr := q.IncrementUserSecurityVersion(ctx, existing.UserID); sErr != nil {
				return sErr
			}
			reuseDetected = true
			reuseUserID = existing.UserID
			return nil
		}

		if existing.ExpiresAt.Before(now) {
			return unauthorizedErr("Refresh token expired")
		}

		user, uErr := q.GetUserByID(ctx, existing.UserID)
		if uErr != nil {
			if errors.Is(uErr, pgx.ErrNoRows) {
				return forbiddenErr("Account deactivated")
			}
			return uErr
		}
		if user.DeletedAt.Valid {
			return forbiddenErr("Account deactivated")
		}

		normEmail := strings.TrimSpace(strings.ToLower(user.Email))
		if parts := strings.Split(normEmail, "@"); len(parts) == 2 && parts[1] == "adypu.edu.in" {
			status, stErr := lookupAuthorizedStudentTx(ctx, tx, normEmail)
			if stErr != nil {
				return stErr
			}
			if status != "ACTIVE" {
				return forbiddenErr("STUDENT_ACCESS_NOT_AUTHORIZED")
			}
		}

		if rErr := q.RevokeRefreshTokenByID(ctx, sqlc.RevokeRefreshTokenByIDParams{
			ID:        existing.ID,
			RevokedAt: pgtype.Timestamptz{Time: now, Valid: true},
		}); rErr != nil {
			return rErr
		}

		newRaw, gErr := GenerateOpaqueToken()
		if gErr != nil {
			return gErr
		}
		var uaText, ipText pgtype.Text
		if userAgent != "" {
			uaText = pgtype.Text{String: userAgent, Valid: true}
		}
		if ipAddress != "" {
			ipText = pgtype.Text{String: ipAddress, Valid: true}
		}

		if cErr := q.CreateRefreshToken(ctx, sqlc.CreateRefreshTokenParams{
			ID:        uuid.New(),
			UserID:    user.ID,
			TokenHash: HashToken(newRaw),
			FamilyID:  existing.FamilyID,
			ExpiresAt: now.Add(RefreshTokenTTL),
			UserAgent: uaText,
			IpAddress: ipText,
		}); cErr != nil {
			return cErr
		}

		accessTok, sErr := s.jwt.Sign(user.ID, user.SecurityVersion)
		if sErr != nil {
			return sErr
		}

		out = TokenResponse{
			AccessToken:  accessTok,
			ExpiresIn:    AccessTokenTTLSeconds,
			RefreshToken: newRaw,
			User: &UserSummary{
				ID:         user.ID.String(),
				Email:      user.Email,
				FullName:   user.FullName,
				GlobalRole: string(user.GlobalRole),
			},
		}
		return nil
	})
	if err != nil {
		return TokenResponse{}, err
	}

	if reuseDetected {
		if s.telemetry != nil {
			_ = s.telemetry.LogSync(ctx, EventInput{
				EventType:     "REUSE_DETECTED",
				UserID:        reuseUserID,
				IP:            ipAddress,
				UserAgent:     userAgent,
				FailureReason: "Refresh token reuse detected; all sessions revoked",
			})
		}
		return TokenResponse{}, unauthorizedErr("Refresh token reuse detected; all sessions revoked")
	}

	return out, nil
}

// Logout revokes the entire refresh token family associated with rawRefreshToken.
func (s *Service) Logout(ctx context.Context, rawRefreshToken string) (uuid.UUID, error) {
	if strings.TrimSpace(rawRefreshToken) == "" || s.pool == nil {
		return uuid.Nil, nil
	}
	tokenHash := HashToken(rawRefreshToken)
	var resolvedUserID uuid.UUID
	err := database.WithSystemTx(ctx, s.pool, func(tx pgx.Tx, q *sqlc.Queries) error {
		existing, found, err := lookupRefreshToken(ctx, tx, tokenHash)
		if err != nil || !found {
			return err
		}
		resolvedUserID = existing.UserID
		if rErr := q.RevokeRefreshTokenFamilyRPC(ctx, existing.FamilyID); rErr != nil {
			return rErr
		}
		// L3: Increment security_version atomically on logout so old access JWTs and SSE streams are invalidated.
		return q.IncrementUserSecurityVersion(ctx, existing.UserID)
	})
	return resolvedUserID, err
}

var pkceChallengeRe = regexp.MustCompile(`^[A-Za-z0-9_-]{43,128}$`)
var pkceVerifierRe = regexp.MustCompile(`^[A-Za-z0-9._~-]{43,128}$`)

// IsValidPKCEChallenge validates an S256 PKCE code_challenge format.
func IsValidPKCEChallenge(challenge string) bool {
	return pkceChallengeRe.MatchString(challenge)
}

// ComputePKCES256Challenge computes the base64url(SHA256(verifier)) S256 challenge.
func ComputePKCES256Challenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

type mobileAuthCodePayload struct {
	Tokens              TokenResponse `json:"tokens"`
	CodeChallenge       string        `json:"code_challenge"`
	CodeChallengeMethod string        `json:"code_challenge_method"`
}

// CreateMobileAuthCode stores a single-use 60-second authorization code in PostgreSQL.
func (s *Service) CreateMobileAuthCode(ctx context.Context, res TokenResponse) (string, error) {
	return s.CreateMobileAuthCodeWithPKCE(ctx, res, "", "")
}

// CreateMobileAuthCodeWithPKCE stores a single-use 60-second authorization code bound to a PKCE S256 challenge.
func (s *Service) CreateMobileAuthCodeWithPKCE(ctx context.Context, res TokenResponse, codeChallenge, method string) (string, error) {
	code, err := GenerateOpaqueToken()
	if err != nil {
		return "", err
	}
	wrapped := mobileAuthCodePayload{
		Tokens:              res,
		CodeChallenge:       codeChallenge,
		CodeChallengeMethod: method,
	}
	rawJSON, err := json.Marshal(wrapped)
	if err != nil {
		return "", fmt.Errorf("auth: marshal mobile auth code payload: %w", err)
	}
	err = database.WithSystemTx(ctx, s.pool, func(_ pgx.Tx, q *sqlc.Queries) error {
		return q.CreateMobileAuthCode(ctx, sqlc.CreateMobileAuthCodeParams{
			Code:      code,
			Column2:   string(rawJSON),
			ExpiresAt: s.now().UTC().Add(mobileAuthCodeTTL),
		})
	})
	if err != nil {
		return "", fmt.Errorf("auth: create mobile auth code: %w", err)
	}
	return code, nil
}

// RedeemMobileAuthCode atomically deletes and returns a valid non-expired mobile auth code payload.
func (s *Service) RedeemMobileAuthCode(ctx context.Context, code string) (*TokenResponse, error) {
	return s.RedeemMobileAuthCodeWithPKCE(ctx, code, "")
}

// RedeemMobileAuthCodeWithPKCE atomically redeems a single-use mobile auth code and verifies the PKCE S256 verifier.
func (s *Service) RedeemMobileAuthCodeWithPKCE(ctx context.Context, code, codeVerifier string) (*TokenResponse, error) {
	if strings.TrimSpace(code) == "" || s.pool == nil {
		return nil, nil
	}
	var payloadJSON string
	err := database.WithSystemTx(ctx, s.pool, func(_ pgx.Tx, q *sqlc.Queries) error {
		p, qErr := q.RedeemMobileAuthCode(ctx, code)
		if qErr != nil {
			return qErr
		}
		payloadJSON = p
		return nil
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	var wrapped mobileAuthCodePayload
	if err := json.Unmarshal([]byte(payloadJSON), &wrapped); err != nil {
		return nil, nil
	}
	if wrapped.CodeChallenge != "" {
		if !pkceVerifierRe.MatchString(codeVerifier) {
			return nil, unauthorizedErr("Invalid PKCE code_verifier")
		}
		computed := ComputePKCES256Challenge(codeVerifier)
		if subtle.ConstantTimeCompare([]byte(computed), []byte(wrapped.CodeChallenge)) != 1 {
			return nil, unauthorizedErr("Invalid PKCE code_verifier")
		}
		return &wrapped.Tokens, nil
	}
	if codeVerifier != "" {
		return nil, unauthorizedErr("Authorization code is not bound to PKCE")
	}
	if wrapped.Tokens.AccessToken != "" {
		return &wrapped.Tokens, nil
	}
	var out TokenResponse
	if err := json.Unmarshal([]byte(payloadJSON), &out); err != nil {
		return nil, nil
	}
	return &out, nil
}

func (s *Service) lookupAuthorizedStudent(ctx context.Context, normalizedEmail string) (string, error) {
	var status string
	err := database.WithSystemTx(ctx, s.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		st, lErr := lookupAuthorizedStudentTx(ctx, tx, normalizedEmail)
		status = st
		return lErr
	})
	return status, err
}

func lookupAuthorizedStudentTx(ctx context.Context, tx pgx.Tx, normalizedEmail string) (string, error) {
	var status string
	err := tx.QueryRow(ctx, "SELECT status::text FROM lookup_authorized_student($1)", normalizedEmail).Scan(&status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("auth: lookup_authorized_student: %w", err)
	}
	return status, nil
}

type refreshTokenRow struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	FamilyID  uuid.UUID
	ExpiresAt time.Time
	RevokedAt pgtype.Timestamptz
}

func lookupRefreshToken(ctx context.Context, tx pgx.Tx, tokenHash string) (refreshTokenRow, bool, error) {
	var row refreshTokenRow
	err := tx.QueryRow(
		ctx,
		"SELECT id, user_id, family_id, expires_at, revoked_at FROM lookup_refresh_token($1)",
		tokenHash,
	).Scan(&row.ID, &row.UserID, &row.FamilyID, &row.ExpiresAt, &row.RevokedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return refreshTokenRow{}, false, nil
		}
		return refreshTokenRow{}, false, fmt.Errorf("auth: lookup_refresh_token: %w", err)
	}
	return row, true, nil
}

func (s *Service) upsertOAuthUserWithRetry(ctx context.Context, sub, email, fullName string) (sqlc.UpsertOAuthUserRow, error) {
	const maxRetries = 3
	for attempt := 0; attempt <= maxRetries; attempt++ {
		var row sqlc.UpsertOAuthUserRow
		err := database.WithSystemTx(ctx, s.pool, func(_ pgx.Tx, q *sqlc.Queries) error {
			r, qErr := q.UpsertOAuthUser(ctx, sqlc.UpsertOAuthUserParams{
				Column1: sub,
				Column2: email,
				Column3: fullName,
			})
			if qErr != nil {
				return qErr
			}
			row = r
			return nil
		})
		if err == nil {
			return row, nil
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlc.UpsertOAuthUserRow{}, forbiddenErr("Account deactivated")
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "U0001" || strings.Contains(pgErr.Message, "ACCOUNT_LINK_CONFLICT") {
				return sqlc.UpsertOAuthUserRow{}, forbiddenErr("Email is already linked to another Google account")
			}
			if pgErr.Code == "23505" && attempt < maxRetries {
				backoff := time.Duration(50*(1<<attempt)) * time.Millisecond
				select {
				case <-ctx.Done():
					return sqlc.UpsertOAuthUserRow{}, ctx.Err()
				case <-time.After(backoff):
					continue
				}
			}
		}
		if strings.Contains(err.Error(), "ACCOUNT_LINK_CONFLICT") || strings.Contains(err.Error(), "U0001") {
			return sqlc.UpsertOAuthUserRow{}, forbiddenErr("Email is already linked to another Google account")
		}
		return sqlc.UpsertOAuthUserRow{}, err
	}
	return sqlc.UpsertOAuthUserRow{}, errors.New("race condition during user creation: user not found")
}
