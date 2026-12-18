package sse

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/httputil"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
	"github.com/nst-sdc/nst--events/services/backend/internal/realtime"
)

// TicketConsumer atomically consumes an SSE ticket JTI once across replicas.
type TicketConsumer interface {
	ConsumeTicket(ctx context.Context, jti, userID uuid.UUID, expiresAt time.Time) (bool, error)
}

// PoolTicketConsumer consumes SSE tickets against PostgreSQL consumed_sse_tickets.
type PoolTicketConsumer struct {
	pool *database.AppPool
}

// NewPoolTicketConsumer constructs a PostgreSQL-backed single-use SSE ticket consumer.
func NewPoolTicketConsumer(pool *database.AppPool) *PoolTicketConsumer {
	return &PoolTicketConsumer{pool: pool}
}

// ConsumeTicket inserts the ticket JTI into consumed_sse_tickets atomically.
// Returns (true, nil) on first use and (false, nil) if already consumed.
func (c *PoolTicketConsumer) ConsumeTicket(ctx context.Context, jti, userID uuid.UUID, expiresAt time.Time) (bool, error) {
	if c == nil || c.pool == nil {
		return true, nil
	}
	var inserted bool
	err := database.WithSystemTx(ctx, c.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		tag, execErr := tx.Exec(ctx, `
			INSERT INTO consumed_sse_tickets (jti, user_id, expires_at)
			VALUES ($1, $2, $3)
			ON CONFLICT (jti) DO NOTHING
		`, jti, userID, expiresAt)
		if execErr != nil {
			return execErr
		}
		inserted = tag.RowsAffected() == 1
		return nil
	})
	return inserted, err
}

const (
	sseTicketPrefix = "sse_v1."
	sseTicketTTL    = 60 * time.Second
)

type ticketContextKey int

const ticketScopeKey ticketContextKey = 1

// TicketClaims binds a short-lived single-use SSE ticket to a user, security_version, and stream scope.
type TicketClaims struct {
	JTI     string `json:"jti"`
	Sub     string `json:"sub"`
	SecVer  int32  `json:"sec_ver"`
	Stream  string `json:"stream"`
	EventID string `json:"event_id,omitempty"`
	Exp     int64  `json:"exp"`
}

// TicketSigner mints and verifies HMAC-SHA256 SSE tickets.
type TicketSigner struct {
	key []byte
	now func() time.Time
}

// NewTicketSigner creates a domain-separated HMAC-SHA256 signer for SSE tickets.
func NewTicketSigner(secret string) *TicketSigner {
	h := sha256.Sum256([]byte("nst-sse-ticket-v1:" + secret))
	return &TicketSigner{
		key: h[:],
		now: time.Now,
	}
}

// Mint creates a short-lived (60s) scope-bound SSE ticket.
func (s *TicketSigner) Mint(userID uuid.UUID, secVer int32, stream string, eventID *uuid.UUID) (string, error) {
	claims := TicketClaims{
		JTI:    uuid.NewString(),
		Sub:    userID.String(),
		SecVer: secVer,
		Stream: stream,
		Exp:    s.now().Add(sseTicketTTL).Unix(),
	}
	if eventID != nil {
		claims.EventID = eventID.String()
	}
	raw, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(raw)
	mac := hmac.New(sha256.New, s.key)
	_, _ = mac.Write([]byte(payload))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return sseTicketPrefix + payload + "." + sig, nil
}

// Verify validates signature, expiry, and user UUID of an SSE ticket.
func (s *TicketSigner) Verify(rawTicket string) (TicketClaims, error) {
	if !strings.HasPrefix(rawTicket, sseTicketPrefix) {
		return TicketClaims{}, errors.New("invalid sse ticket prefix")
	}
	rest := strings.TrimPrefix(rawTicket, sseTicketPrefix)
	parts := strings.Split(rest, ".")
	if len(parts) != 2 {
		return TicketClaims{}, errors.New("malformed sse ticket")
	}
	payload, sig := parts[0], parts[1]

	mac := hmac.New(sha256.New, s.key)
	_, _ = mac.Write([]byte(payload))
	expectedSig := mac.Sum(nil)
	actualSig, err := base64.RawURLEncoding.DecodeString(sig)
	if err != nil || !hmac.Equal(actualSig, expectedSig) {
		return TicketClaims{}, errors.New("invalid sse ticket signature")
	}

	rawJSON, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return TicketClaims{}, errors.New("invalid sse ticket encoding")
	}
	var claims TicketClaims
	if err := json.Unmarshal(rawJSON, &claims); err != nil {
		return TicketClaims{}, errors.New("invalid sse ticket claims")
	}
	if _, err := uuid.Parse(claims.Sub); err != nil {
		return TicketClaims{}, errors.New("invalid sse ticket subject")
	}
	if s.now().Unix() > claims.Exp {
		return TicketClaims{}, errors.New("sse ticket expired")
	}
	return claims, nil
}

// WithTicketScope attaches verified SSE ticket claims to ctx.
func WithTicketScope(ctx context.Context, claims TicketClaims) context.Context {
	return context.WithValue(ctx, ticketScopeKey, claims)
}

// TicketScopeFromContext extracts verified SSE ticket claims if authenticated via ?ticket=.
func TicketScopeFromContext(ctx context.Context) (TicketClaims, bool) {
	c, ok := ctx.Value(ticketScopeKey).(TicketClaims)
	return c, ok
}

// AuthenticateSSEOrTicket wraps authn to accept ?ticket=<sse_v1...> or Authorization: Bearer <jwt>.
// Legacy ?token=<jwt> query strings are rejected (P3-02).
func AuthenticateSSEOrTicket(authn middleware.Authenticator, signer *TicketSigner, next http.Handler, consumers ...TicketConsumer) http.Handler {
	var consumer TicketConsumer
	if len(consumers) > 0 {
		consumer = consumers[0]
	}
	bearerOnly := middleware.Authenticate(authn, nil)(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rawTicket := strings.TrimSpace(r.URL.Query().Get("ticket")); rawTicket != "" && signer != nil {
			claims, err := signer.Verify(rawTicket)
			if err != nil {
				writeProblem(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or expired SSE ticket")
				return
			}
			uid, _ := uuid.Parse(claims.Sub)
			if consumer != nil {
				jti, jtiErr := uuid.Parse(claims.JTI)
				if jtiErr != nil {
					writeProblem(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid SSE ticket identifier")
					return
				}
				ok, cErr := consumer.ConsumeTicket(r.Context(), jti, uid, time.Unix(claims.Exp, 0).UTC())
				if cErr != nil {
					writeProblem(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "Unable to verify SSE ticket")
					return
				}
				if !ok {
					writeProblem(w, http.StatusUnauthorized, "UNAUTHORIZED", "SSE ticket has already been used")
					return
				}
			}
			ctx := middleware.WithAuthenticatedUserID(r.Context(), uid)
			ctx = WithTicketScope(ctx, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}
		bearerOnly.ServeHTTP(w, r)
	})
}

type issueTicketRequest struct {
	Stream  string `json:"stream"`
	EventID string `json:"event_id,omitempty"`
}

// IssueTicket mints a short-lived (60s) scope-bound SSE ticket for browser EventSource clients.
func (h *Handler) IssueTicket(w http.ResponseWriter, r *http.Request) {
	if h.signer == nil {
		writeProblem(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "SSE ticket signing unavailable")
		return
	}
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeProblem(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var req issueTicketRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		writeProblem(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON request body")
		return
	}

	var eventIDPtr *uuid.UUID
	switch req.Stream {
	case realtime.StreamTypeNotificationsLive:
		// User-scoped notification stream; no event_id needed.
	case realtime.StreamTypeEventLive:
		evID, err := uuid.Parse(strings.TrimSpace(req.EventID))
		if err != nil {
			writeProblem(w, http.StatusUnprocessableEntity, "UNPROCESSABLE_ENTITY", "Invalid event_id format")
			return
		}
		if _, err := h.store.CheckEventReadForSSE(r.Context(), userID, evID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeProblem(w, http.StatusNotFound, "NOT_FOUND", "Event not found")
				return
			}
			writeProblem(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Failed to verify event access")
			return
		}
		eventIDPtr = &evID
	default:
		writeProblem(w, http.StatusBadRequest, "BAD_REQUEST", "Unsupported stream type")
		return
	}

	secVer, err := h.store.CheckUserActiveForSSE(r.Context(), userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeProblem(w, http.StatusUnauthorized, "UNAUTHORIZED", "Account deactivated or not found")
			return
		}
		writeProblem(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Failed to verify user status")
		return
	}

	ticket, err := h.signer.Mint(userID, secVer, req.Stream, eventIDPtr)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Failed to issue SSE ticket")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"ticket":     ticket,
		"expires_in": int(sseTicketTTL.Seconds()),
	})
}
