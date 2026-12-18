package database

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestMapErrorCustomSQLStates(t *testing.T) {
	cases := []struct {
		name       string
		pgErr      *pgconn.PgError
		wantStatus int
		wantCode   string
	}{
		{"U0001 unauthorized", &pgconn.PgError{Code: "U0001"}, http.StatusUnprocessableEntity, "UNAUTHORIZED"},
		{"U0007 geofence", &pgconn.PgError{Code: "U0007"}, http.StatusUnprocessableEntity, "OUTSIDE_GEOFENCE"},
		{"U0008 mock location", &pgconn.PgError{Code: "U0008"}, http.StatusUnprocessableEntity, "MOCK_LOCATION_REJECTED"},
		{"U0020 in team", &pgconn.PgError{Code: "U0020"}, http.StatusBadRequest, "ALREADY_IN_TEAM"},
		{"U0031 audience", &pgconn.PgError{Code: "U0031"}, http.StatusForbidden, "AUDIENCE_NOT_ELIGIBLE"},
		{"U0032 event not found", &pgconn.PgError{Code: "U0032"}, http.StatusNotFound, "EVENT_NOT_FOUND"},
		{"U0034 team not found", &pgconn.PgError{Code: "U0034", Message: "Team not found"}, http.StatusNotFound, "TEAM_NOT_FOUND"},
		{"U0034 already registered", &pgconn.PgError{Code: "U0034", Message: "ALREADY_REGISTERED"}, http.StatusConflict, "ALREADY_REGISTERED"},
		{"U0035 individual blocked", &pgconn.PgError{Code: "U0035", Message: "Individual registration is not permitted for team events"}, http.StatusBadRequest, "INDIVIDUAL_REGISTRATION_NOT_PERMITTED"},
		{"U0035 team unsupported", &pgconn.PgError{Code: "U0035", Message: "Event does not support teams"}, http.StatusUnprocessableEntity, "TEAM_NOT_SUPPORTED"},
		{"U0056 registration closed", &pgconn.PgError{Code: "U0056"}, http.StatusBadRequest, "REGISTRATION_CLOSED"},
		{"U0059 reg mode invariant", &pgconn.PgError{Code: "U0059"}, http.StatusUnprocessableEntity, "CANNOT_CHANGE_REGISTRATION_MODE"},
		{"42501 rls denied", &pgconn.PgError{Code: "42501"}, http.StatusForbidden, "RLS_DENIED"},
		{"23505 unique default", &pgconn.PgError{Code: "23505"}, http.StatusConflict, "ALREADY_EXISTS"},
		{"23505 reg conflict", &pgconn.PgError{Code: "23505", ConstraintName: "event_registrations_event_user_idx"}, http.StatusConflict, "ALREADY_EXISTS"},
		{"23503 fk violation", &pgconn.PgError{Code: "23503"}, http.StatusUnprocessableEntity, "FOREIGN_KEY_VIOLATION"},
		{"23514 check violation", &pgconn.PgError{Code: "23514"}, http.StatusBadRequest, "CHECK_CONSTRAINT_VIOLATION"},
		{"P0001 unauthorized", &pgconn.PgError{Code: "P0001", Message: "ERROR: UNAUTHORIZED"}, http.StatusForbidden, "UNAUTHORIZED"},
		{"P0001 not found", &pgconn.PgError{Code: "P0001", Message: "Session not found"}, http.StatusNotFound, "RESOURCE_NOT_FOUND"},
		{"42P01 schema fail closed", &pgconn.PgError{Code: "42P01", Message: "relation secret_table does not exist"}, http.StatusInternalServerError, "INTERNAL_ERROR"},
		{"08006 conn fail closed", &pgconn.PgError{Code: "08006", Message: "connection failure to 10.0.0.5"}, http.StatusInternalServerError, "INTERNAL_ERROR"},
		{"XX000 internal fail closed", &pgconn.PgError{Code: "XX000", Message: "internal bug"}, http.StatusInternalServerError, "INTERNAL_ERROR"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mapped := MapError(tc.pgErr)
			if mapped.HTTPStatus != tc.wantStatus {
				t.Errorf("HTTPStatus = %d, want %d", mapped.HTTPStatus, tc.wantStatus)
			}
			if mapped.Code != tc.wantCode {
				t.Errorf("Code = %q, want %q", mapped.Code, tc.wantCode)
			}
			if strings.Contains(mapped.Detail, "secret_table") || strings.Contains(mapped.Detail, "10.0.0.5") {
				t.Errorf("Detail leaked internal info: %q", mapped.Detail)
			}
		})
	}
}

func TestMapErrorNonPg(t *testing.T) {
	if got := MapError(pgx.ErrNoRows); got.HTTPStatus != http.StatusNotFound {
		t.Errorf("ErrNoRows status = %d, want 404", got.HTTPStatus)
	}
	if got := MapError(context.Canceled); got.HTTPStatus != http.StatusServiceUnavailable {
		t.Errorf("Canceled status = %d, want 503", got.HTTPStatus)
	}
	if got := MapError(errors.New("raw password=123")); got.HTTPStatus != http.StatusInternalServerError || strings.Contains(got.Detail, "123") {
		t.Errorf("unexpected generic error mapping: %+v", got)
	}
}
