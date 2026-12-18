package database

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	errTypeBadRequest          = "https://api.nstsdc.org/errors/bad-request"
	errTypeForbidden           = "https://api.nstsdc.org/errors/forbidden"
	errTypeNotFound            = "https://api.nstsdc.org/errors/not-found"
	errTypeConflict            = "https://api.nstsdc.org/errors/conflict"
	errTypeUnprocessableEntity = "https://api.nstsdc.org/errors/unprocessable-entity"
	errTypeInternal            = "https://api.nstsdc.org/errors/internal-server-error"
)

// DomainError represents a sanitized, client-safe error mapped from PostgreSQL SQLSTATE codes.
type DomainError struct {
	HTTPStatus int
	Type       string
	Title      string
	Code       string
	Detail     string
	Err        error
}

func (e *DomainError) Error() string {
	if e.Code != "" {
		return e.Code + ": " + e.Detail
	}
	return e.Detail
}

func (e *DomainError) Unwrap() error {
	return e.Err
}

type sqlstateEntry struct {
	code   string
	status int
	title  string
	errTyp string
	detail string
}

// Verified mappings from apps/api/src/lib/errors/database-error-mapper.ts (U0001-U0059).
var customSQLStateMap = map[string]sqlstateEntry{
	"U0001": {"UNAUTHORIZED", http.StatusUnprocessableEntity, "Unprocessable Entity", errTypeUnprocessableEntity, "You are not authorized to perform this action"},
	"U0002": {"WAITLISTED", http.StatusUnprocessableEntity, "Unprocessable Entity", errTypeUnprocessableEntity, "Your registration is waitlisted"},
	"U0003": {"NOT_REGISTERED", http.StatusUnprocessableEntity, "Unprocessable Entity", errTypeUnprocessableEntity, "You are not registered for this event"},
	"U0004": {"REGISTRATION_NOT_ELIGIBLE", http.StatusUnprocessableEntity, "Unprocessable Entity", errTypeUnprocessableEntity, "Your registration is not eligible"},
	"U0005": {"SESSION_CLOSED", http.StatusUnprocessableEntity, "Unprocessable Entity", errTypeUnprocessableEntity, "This attendance session is closed"},
	"U0006": {"EVENT_LOCKED", http.StatusUnprocessableEntity, "Unprocessable Entity", errTypeUnprocessableEntity, "This event is locked"},
	"U0007": {"OUTSIDE_GEOFENCE", http.StatusUnprocessableEntity, "Unprocessable Entity", errTypeUnprocessableEntity, "You are outside the allowed location"},
	"U0008": {"MOCK_LOCATION_REJECTED", http.StatusUnprocessableEntity, "Unprocessable Entity", errTypeUnprocessableEntity, "Mock location detected"},
	"U0009": {"LOCATION_UNAVAILABLE", http.StatusUnprocessableEntity, "Unprocessable Entity", errTypeUnprocessableEntity, "Location data is unavailable"},
	"U0010": {"INVALID_LOCATION", http.StatusUnprocessableEntity, "Unprocessable Entity", errTypeUnprocessableEntity, "Location data is invalid"},
	"U0011": {"LOCATION_UNRELIABLE", http.StatusUnprocessableEntity, "Unprocessable Entity", errTypeUnprocessableEntity, "Location accuracy is insufficient"},
	"U0012": {"ACADEMIC_PROFILE_MISSING", http.StatusUnprocessableEntity, "Unprocessable Entity", errTypeUnprocessableEntity, "Academic profile is required"},
	"U0013": {"ACADEMICALLY_INELIGIBLE", http.StatusUnprocessableEntity, "Unprocessable Entity", errTypeUnprocessableEntity, "You are not academically eligible"},
	"U0014": {"SIGNATURE_ALREADY_CONSUMED", http.StatusUnprocessableEntity, "Unprocessable Entity", errTypeUnprocessableEntity, "This QR code has already been used"},
	"U0020": {"ALREADY_IN_TEAM", http.StatusBadRequest, "Bad Request", errTypeBadRequest, "You are already in a team for this event"},
	"U0021": {"TEAM_FULL", http.StatusBadRequest, "Bad Request", errTypeBadRequest, "This team is already full"},
	"U0022": {"EVENT_CAPACITY_FULL", http.StatusBadRequest, "Bad Request", errTypeBadRequest, "Event capacity is full"},
	"U0023": {"TEAM_CANCELLED", http.StatusBadRequest, "Bad Request", errTypeBadRequest, "This team is cancelled"},
	"U0024": {"INVITATION_EXPIRED", http.StatusBadRequest, "Bad Request", errTypeBadRequest, "This invitation has expired"},
	"U0025": {"INVITATION_INVALID", http.StatusBadRequest, "Bad Request", errTypeBadRequest, "This invitation is invalid"},
	"U0026": {"INVITATION_NOT_FOR_USER", http.StatusBadRequest, "Bad Request", errTypeBadRequest, "This invitation is not for you"},
	"U0027": {"INDIVIDUAL_REGISTRATION_NOT_PERMITTED", http.StatusBadRequest, "Bad Request", errTypeBadRequest, "Individual registration is not permitted for team events"},
	"U0030": {"EVENT_LOCKED", http.StatusBadRequest, "Bad Request", errTypeBadRequest, "This event is locked"},
	"U0031": {"AUDIENCE_NOT_ELIGIBLE", http.StatusForbidden, "Forbidden", errTypeForbidden, "You are not academically eligible"},
	"U0032": {"EVENT_NOT_FOUND", http.StatusNotFound, "Not Found", errTypeNotFound, "Event not found"},
	"U0033": {"EVENT_NOT_PUBLISHED", http.StatusUnprocessableEntity, "Unprocessable Entity", errTypeUnprocessableEntity, "Event is not published"},
	"U0037": {"INVITATION_NOT_FOUND", http.StatusNotFound, "Not Found", errTypeNotFound, "Invitation not found"},
	"U0038": {"REGISTRATION_NOT_FOUND", http.StatusNotFound, "Not Found", errTypeNotFound, "Registration not found"},
	"U0039": {"MEMBER_NOT_IN_TEAM", http.StatusNotFound, "Not Found", errTypeNotFound, "Member not found in team"},
	"U0040": {"LEADER_CANNOT_LEAVE", http.StatusBadRequest, "Bad Request", errTypeBadRequest, "Leader cannot leave without transferring leadership"},
	"U0041": {"NEW_LEADER_NOT_ACTIVE", http.StatusBadRequest, "Bad Request", errTypeBadRequest, "New leader must be an active team member"},
	"U0043": {"EVENT_MUST_BE_DRAFT", http.StatusUnprocessableEntity, "Unprocessable Entity", errTypeUnprocessableEntity, "Event must be in DRAFT state"},
	"U0044": {"EVENT_MUST_BE_PENDING", http.StatusUnprocessableEntity, "Unprocessable Entity", errTypeUnprocessableEntity, "Event must be in PENDING_APPROVAL state"},
	"U0045": {"RACE_CONDITION_STATE", http.StatusConflict, "Conflict", errTypeConflict, "Event state changed during transaction"},
	"U0046": {"RACE_CONDITION_LOCKED", http.StatusConflict, "Conflict", errTypeConflict, "Event is already locked"},
	"U0047": {"RACE_CONDITION_UNLOCKED", http.StatusConflict, "Conflict", errTypeConflict, "Event is already unlocked"},
	"U0048": {"DISPUTE_WINDOW_EXPIRED", http.StatusUnprocessableEntity, "Unprocessable Entity", errTypeUnprocessableEntity, "The dispute window has expired"},
	"U0049": {"SESSION_CLOSED", http.StatusUnprocessableEntity, "Unprocessable Entity", errTypeUnprocessableEntity, "This attendance session is closed"},
	"U0050": {"TEAM_NOT_WAITLISTED", http.StatusBadRequest, "Bad Request", errTypeBadRequest, "Team is not waitlisted"},
	"U0051": {"DISPUTE_NOT_FOUND", http.StatusNotFound, "Not Found", errTypeNotFound, "Dispute not found"},
	"U0052": {"DISPUTE_ALREADY_RESOLVED", http.StatusBadRequest, "Bad Request", errTypeBadRequest, "Dispute is already resolved"},
	"U0053": {"INVALID_RESOLUTION", http.StatusBadRequest, "Bad Request", errTypeBadRequest, "Invalid resolution status"},
	"U0054": {"ATTENDANCE_ALREADY_RECORDED", http.StatusConflict, "Conflict", errTypeConflict, "Attendance is already recorded"},
	"U0055": {"TEAM_NAME_TAKEN", http.StatusConflict, "Conflict", errTypeConflict, "This team name is already taken for this event"},
	"U0056": {"REGISTRATION_CLOSED", http.StatusBadRequest, "Bad Request", errTypeBadRequest, "Registration is not open for this event"},
	"U0057": {"EVENT_PARTICIPANT_CAPACITY_FULL", http.StatusBadRequest, "Bad Request", errTypeBadRequest, "Event participant capacity is full"},
	"U0058": {"EVENT_HAS_DEPENDENT_RECORDS", http.StatusUnprocessableEntity, "Unprocessable Entity", errTypeUnprocessableEntity, "Cannot delete an event with existing registrations or historical records"},
	"U0059": {"CANNOT_CHANGE_REGISTRATION_MODE", http.StatusUnprocessableEntity, "Unprocessable Entity", errTypeUnprocessableEntity, "Cannot change registration mode to NOT_REQUIRED when registrations or teams already exist"},
}

var (
	reP0001Unauthorized = regexp.MustCompile(`(?i)(?:^|\b)(?:ERROR:\s*)?(?:UNAUTHORIZED|FORBIDDEN)\b`)
	reP0001NotFound     = regexp.MustCompile(`(?i)(?:^|\b)(?:ERROR:\s*)?(?:ATTENDANCE_NOT_FOUND|(?:Event|Session|Dispute|Team|Member|Invitation|Registration) not found)\b`)
	reP0001EventLocked  = regexp.MustCompile(`(?i)(?:^|\b)(?:ERROR:\s*)?(?:EVENT_LOCKED|Event is locked)\b`)
	reP0001SessionClose = regexp.MustCompile(`(?:^|\b)(?:ERROR:\s*)?SESSION_CLOSED\b`)
)

// MapError translates PostgreSQL errors into sanitized DomainError values without leaking SQL or credentials.
func MapError(err error) *DomainError {
	if err == nil {
		return nil
	}

	var existing *DomainError
	if errors.As(err, &existing) {
		return existing
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return &DomainError{
			HTTPStatus: http.StatusNotFound,
			Type:       errTypeNotFound,
			Title:      "Not Found",
			Code:       "RESOURCE_NOT_FOUND",
			Detail:     "Resource not found",
			Err:        err,
		}
	}

	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return &DomainError{
			HTTPStatus: http.StatusServiceUnavailable,
			Type:       errTypeInternal,
			Title:      "Service Unavailable",
			Code:       "REQUEST_TIMEOUT_OR_CANCELED",
			Detail:     "The database operation was canceled or timed out",
			Err:        err,
		}
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return mapPgError(pgErr, err)
	}

	return internalDomainError(err)
}

func mapPgError(pgErr *pgconn.PgError, orig error) *DomainError {
	code := pgErr.Code

	switch code {
	case "42501":
		return &DomainError{
			HTTPStatus: http.StatusForbidden,
			Type:       errTypeForbidden,
			Title:      "Forbidden",
			Code:       "RLS_DENIED",
			Detail:     "Access denied by Row-Level Security",
			Err:        orig,
		}
	case "23505":
		detail := "A resource with this identifier already exists"
		if pgErr.ConstraintName != "" {
			switch pgErr.ConstraintName {
			case "event_registrations_event_user_idx":
				detail = "You are already registered for this event"
			case "attendance_records_session_id_user_id_key":
				detail = "Attendance is already recorded"
			case "teams_event_id_normalized_name_key":
				detail = "This team name is already taken for this event"
			}
		}
		return &DomainError{
			HTTPStatus: http.StatusConflict,
			Type:       errTypeConflict,
			Title:      "Conflict",
			Code:       "ALREADY_EXISTS",
			Detail:     detail,
			Err:        orig,
		}
	case "23503":
		return &DomainError{
			HTTPStatus: http.StatusUnprocessableEntity,
			Type:       errTypeUnprocessableEntity,
			Title:      "Unprocessable Entity",
			Code:       "FOREIGN_KEY_VIOLATION",
			Detail:     "Referenced resource does not exist or cannot be removed",
			Err:        orig,
		}
	case "22P02":
		return &DomainError{
			HTTPStatus: http.StatusBadRequest,
			Type:       errTypeBadRequest,
			Title:      "Bad Request",
			Code:       "INVALID_INPUT",
			Detail:     "Invalid input value or enum syntax",
			Err:        orig,
		}
	case "23514":
		return &DomainError{
			HTTPStatus: http.StatusBadRequest,
			Type:       errTypeBadRequest,
			Title:      "Bad Request",
			Code:       "CHECK_CONSTRAINT_VIOLATION",
			Detail:     "Submitted values violate a data integrity constraint",
			Err:        orig,
		}
	case "U0034":
		if strings.Contains(pgErr.Message, "ALREADY_REGISTERED") {
			return &DomainError{
				HTTPStatus: http.StatusConflict,
				Type:       errTypeConflict,
				Title:      "Conflict",
				Code:       "ALREADY_REGISTERED",
				Detail:     "You are already registered for this event",
				Err:        orig,
			}
		}
		return &DomainError{
			HTTPStatus: http.StatusNotFound,
			Type:       errTypeNotFound,
			Title:      "Not Found",
			Code:       "TEAM_NOT_FOUND",
			Detail:     "Team not found",
			Err:        orig,
		}
	case "U0035":
		if strings.Contains(pgErr.Message, "Individual registration is not permitted for team events") {
			return &DomainError{
				HTTPStatus: http.StatusBadRequest,
				Type:       errTypeBadRequest,
				Title:      "Bad Request",
				Code:       "INDIVIDUAL_REGISTRATION_NOT_PERMITTED",
				Detail:     "Individual registration is not permitted for team events",
				Err:        orig,
			}
		}
		return &DomainError{
			HTTPStatus: http.StatusUnprocessableEntity,
			Type:       errTypeUnprocessableEntity,
			Title:      "Unprocessable Entity",
			Code:       "TEAM_NOT_SUPPORTED",
			Detail:     "Event does not support teams",
			Err:        orig,
		}
	case "P0001":
		if reP0001Unauthorized.MatchString(pgErr.Message) {
			return &DomainError{
				HTTPStatus: http.StatusForbidden,
				Type:       errTypeForbidden,
				Title:      "Forbidden",
				Code:       "UNAUTHORIZED",
				Detail:     "You are not authorized to perform this action",
				Err:        orig,
			}
		}
		if reP0001NotFound.MatchString(pgErr.Message) {
			return &DomainError{
				HTTPStatus: http.StatusNotFound,
				Type:       errTypeNotFound,
				Title:      "Not Found",
				Code:       "RESOURCE_NOT_FOUND",
				Detail:     "Resource not found",
				Err:        orig,
			}
		}
		if reP0001EventLocked.MatchString(pgErr.Message) {
			return &DomainError{
				HTTPStatus: http.StatusUnprocessableEntity,
				Type:       errTypeUnprocessableEntity,
				Title:      "Unprocessable Entity",
				Code:       "EVENT_LOCKED",
				Detail:     "This event is locked",
				Err:        orig,
			}
		}
		if reP0001SessionClose.MatchString(pgErr.Message) {
			return &DomainError{
				HTTPStatus: http.StatusUnprocessableEntity,
				Type:       errTypeUnprocessableEntity,
				Title:      "Unprocessable Entity",
				Code:       "SESSION_CLOSED",
				Detail:     "This attendance session is closed",
				Err:        orig,
			}
		}
		return internalDomainError(orig)
	}

	if entry, ok := customSQLStateMap[code]; ok {
		return &DomainError{
			HTTPStatus: entry.status,
			Type:       entry.errTyp,
			Title:      entry.title,
			Code:       entry.code,
			Detail:     entry.detail,
			Err:        orig,
		}
	}

	return internalDomainError(orig)
}

func internalDomainError(err error) *DomainError {
	return &DomainError{
		HTTPStatus: http.StatusInternalServerError,
		Type:       errTypeInternal,
		Title:      "Internal Server Error",
		Code:       "INTERNAL_ERROR",
		Detail:     "An unexpected error occurred",
		Err:        err,
	}
}
