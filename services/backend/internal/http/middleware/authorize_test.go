package middleware_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/httputil"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

func TestAuthorizerMalformedAndMissingIDs(t *testing.T) {
	t.Parallel()

	authz := middleware.NewAuthorizer(nil, nil)
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	cases := []struct {
		name       string
		mw         func(http.Handler) http.Handler
		wantStatus int
	}{
		{
			name: "malformed club UUID returns 400",
			mw: authz.CanManageClubDetails(func(_ *http.Request) (uuid.UUID, error) {
				return uuid.Nil, httputil.BadRequest("Invalid id UUID")
			}),
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "malformed event UUID returns 400",
			mw: authz.CanManageEvent(func(_ *http.Request) (uuid.UUID, error) {
				return uuid.Nil, httputil.BadRequest("Invalid id UUID")
			}),
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "422 DomainError from event extractor returns 422",
			mw: authz.CanApproveEvent(func(_ *http.Request) (uuid.UUID, error) {
				return uuid.Nil, &httputil.DomainError{
					Status: http.StatusUnprocessableEntity,
					Code:   "UNPROCESSABLE_ENTITY",
					Detail: "Malformed event identifier",
				}
			}),
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name: "generic extractor error returns 400",
			mw: authz.CanViewClubOversight(func(_ *http.Request) (uuid.UUID, error) {
				return uuid.Nil, errors.New("bad id")
			}),
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "missing resource during event lookup returns 404",
			mw: authz.CanLockEvent(func(_ *http.Request) (uuid.UUID, error) {
				return uuid.Nil, pgx.ErrNoRows
			}),
			wantStatus: http.StatusNotFound,
		},
		{
			name: "nil club UUID returns 403",
			mw: authz.CanManageClubMembers(func(_ *http.Request) (uuid.UUID, error) {
				return uuid.Nil, nil
			}),
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "nil club extractor returns 403",
			mw:         authz.CanManageClubDetails(nil),
			wantStatus: http.StatusForbidden,
		},
		{
			name: "nil event UUID returns 403",
			mw: authz.CanManageEvent(func(_ *http.Request) (uuid.UUID, error) {
				return uuid.Nil, nil
			}),
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "nil event extractor returns 403",
			mw:         authz.CanApproveEvent(nil),
			wantStatus: http.StatusForbidden,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/test", nil)
			rec := httptest.NewRecorder()
			tc.mw(nextHandler).ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("got status %d, want %d (body: %s)", rec.Code, tc.wantStatus, rec.Body.String())
			}
		})
	}
}
