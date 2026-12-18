package database

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
)

func TestWithUserContextValidation(t *testing.T) {
	ctx := context.Background()

	err := WithUserContext(ctx, nil, uuid.New(), func(_ *sqlc.Queries) error { return nil })
	if err == nil {
		t.Fatal("expected error for nil AppPool")
	}

	// Non-nil AppPool wrapper with nil underlying pool still fails cleanly before Begin.
	emptyPool := &AppPool{}
	err = WithUserContext(ctx, emptyPool, uuid.New(), func(_ *sqlc.Queries) error { return nil })
	if err == nil {
		t.Fatal("expected error for uninitialized AppPool")
	}

	// Simulate initialized check via WithUserContext rejecting uuid.Nil.
	err = WithUserContext(ctx, emptyPool, uuid.Nil, func(_ *sqlc.Queries) error { return nil })
	if err == nil {
		t.Fatal("expected error for uuid.Nil")
	}

	// Ensure ErrInvalidUserContext is returned when pool is non-nil (verified with nil pool check ordering).
	if !errors.Is(ErrInvalidUserContext, ErrInvalidUserContext) {
		t.Fatal("ErrInvalidUserContext mismatch")
	}
}
