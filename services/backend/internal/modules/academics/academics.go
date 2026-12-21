// Package academics implements /v1/academic-batches and /v1/academic-programs.
package academics

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/http/httputil"
)

// Handler serves /v1/academic-batches and /v1/academic-programs.
type Handler struct {
	pool *database.AppPool
}

// NewHandler constructs an academics Handler.
func NewHandler(pool *database.AppPool) *Handler {
	return &Handler{pool: pool}
}

func requireAcademicReader(ctx context.Context, q *sqlc.Queries, callerID uuid.UUID) error {
	user, err := q.GetUserByID(ctx, callerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httputil.Forbidden("User not found")
		}
		return err
	}
	if user.DeletedAt.Valid {
		return httputil.Forbidden("Account deactivated")
	}
	if slices.Contains([]string{"PLATFORM_ADMIN", "FACULTY_ADMIN"}, string(user.GlobalRole)) {
		return nil
	}
	_, err = q.GetAnyOrganizerClubMembership(ctx, sqlc.GetAnyOrganizerClubMembershipParams{
		UserID:  callerID,
		Column2: []string{"CLUB_ADMIN", "CORE_MEMBER"},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httputil.Forbidden("Unauthorized: Must be a Platform/Faculty Admin or an authorized Club organizer.")
		}
		return err
	}
	return nil
}

// ListBatches handles GET /v1/academic-batches.
func (h *Handler) ListBatches(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var items []map[string]any
	err = database.WithUserContext(ctx, h.pool, uid, func(q *sqlc.Queries) error {
		if aErr := requireAcademicReader(ctx, q, uid); aErr != nil {
			return aErr
		}
		rows, qErr := q.ListAcademicBatchesWithProgram(ctx)
		if qErr != nil {
			return qErr
		}
		items = make([]map[string]any, 0, len(rows))
		for _, b := range rows {
			items = append(items, map[string]any{
				"id":              b.ID.String(),
				"display_name":    fmt.Sprintf("%s (%d–%d)", b.ProgramCode, b.AdmissionYear, b.GraduationYear),
				"programId":       b.ProgramID.String(),
				"program_id":      b.ProgramID.String(),
				"admissionYear":   b.AdmissionYear,
				"admission_year":  b.AdmissionYear,
				"graduationYear":  b.GraduationYear,
				"graduation_year": b.GraduationYear,
				"createdAt":       b.CreatedAt.UTC().Format(time.RFC3339Nano),
				"created_at":      b.CreatedAt.UTC().Format(time.RFC3339Nano),
				"program": map[string]any{
					"id":   b.ProgramID.String(),
					"name": b.ProgramName,
					"code": b.ProgramCode,
				},
			})
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// ListPrograms handles GET /v1/academic-programs.
func (h *Handler) ListPrograms(w http.ResponseWriter, r *http.Request) {
	uid, err := httputil.RequireUserID(r)
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	ctx := r.Context()
	var items []map[string]any
	err = database.WithUserContext(ctx, h.pool, uid, func(q *sqlc.Queries) error {
		if aErr := requireAcademicReader(ctx, q, uid); aErr != nil {
			return aErr
		}
		rows, qErr := q.ListAcademicProgramsWithCount(ctx)
		if qErr != nil {
			return qErr
		}
		items = make([]map[string]any, 0, len(rows))
		for _, p := range rows {
			items = append(items, map[string]any{
				"id":         p.ID.String(),
				"name":       p.Name,
				"code":       p.Code,
				"batchCount": p.BatchCount,
				"createdAt":  p.CreatedAt.UTC().Format(time.RFC3339Nano),
				"created_at": p.CreatedAt.UTC().Format(time.RFC3339Nano),
				"_count": map[string]any{
					"batches": p.BatchCount,
				},
			})
		}
		return nil
	})
	if err != nil {
		httputil.HandleError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}
