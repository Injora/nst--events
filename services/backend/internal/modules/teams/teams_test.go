package teams

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/middleware"
)

func TestParseEventTeamBounds(t *testing.T) {
	minSize, maxSize := parseEventTeamBounds([]byte(`{"minimum_team_size":2,"maximum_team_size":4}`))
	if minSize == nil || *minSize != 2 || maxSize == nil || *maxSize != 4 {
		t.Fatalf("unexpected bounds: min=%v max=%v", minSize, maxSize)
	}

	minSize, maxSize = parseEventTeamBounds(nil)
	if minSize != nil || maxSize != nil {
		t.Fatalf("expected nil bounds for empty metadata")
	}

	minSize, maxSize = parseEventTeamBounds([]byte(`{invalid`))
	if minSize != nil || maxSize != nil {
		t.Fatalf("expected nil bounds for invalid json")
	}
}

func TestBuildTeamListItemDefaults(t *testing.T) {
	id := uuid.New()
	leaderID := uuid.New()
	minSize := 3
	proj := teamProjections{
		counts:      map[uuid.UUID]int{id: 2},
		leaderNames: map[uuid.UUID]string{},
		rosters:     map[uuid.UUID][]teamMemberDTO{},
	}

	item := buildTeamListItem(id, "Alpha", leaderID, "REGISTERED", &minSize, proj)
	if !item.BelowMinimum {
		t.Fatalf("expected BelowMinimum=true when 2 < 3 and REGISTERED")
	}
	if item.LeaderName != "Team Leader" {
		t.Fatalf("expected fallback LeaderName 'Team Leader', got %q", item.LeaderName)
	}
	if item.Members == nil || len(item.Members) != 0 {
		t.Fatalf("expected non-nil empty Members slice")
	}
}

func TestCreateTeamValidationRejectsShortOrLongNames(t *testing.T) {
	h := NewHandler(nil)
	r := chi.NewRouter()
	authn := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := middleware.WithAuthenticatedUserID(req.Context(), uuid.New())
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	}
	h.MountEventRoutes(r, authn)

	for _, name := range []string{"ab", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"} {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/"+uuid.New().String()+"/teams", bytes.NewBufferString(`{"team_name":"`+name+`"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("team_name=%q expected 400, got %d", name, rec.Code)
		}
	}
}

func TestJoinTeamValidationRejectsMissingEventID(t *testing.T) {
	h := NewHandler(nil)
	r := chi.NewRouter()
	authn := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := middleware.WithAuthenticatedUserID(req.Context(), uuid.New())
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	}
	h.MountTeamRoutes(r, authn)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/"+uuid.New().String()+"/join", bytes.NewBufferString(`{}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing eventId, got %d", rec.Code)
	}
}
