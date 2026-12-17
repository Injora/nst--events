package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/modules/notifications"
)

// RunFormReleaseSweep atomically claims newly released event forms and enqueues SYSTEM_ALERT notifications.
func RunFormReleaseSweep(ctx context.Context, qtxFactory func(context.Context, func(pgx.Tx, *sqlc.Queries) error) error, logger *slog.Logger) (int, error) {
	enqueued := 0
	err := qtxFactory(ctx, func(tx pgx.Tx, q *sqlc.Queries) error {
		forms, err := q.ClaimReleasedEventForms(ctx)
		if err != nil {
			return err
		}
		for _, form := range forms {
			users, uErr := q.ListRegisteredUsersForEvent(ctx, form.EventID)
			if uErr != nil {
				return uErr
			}
			for _, uid := range users {
				if nErr := notifications.Enqueue(ctx, tx, notifications.EnqueueParams{
					UserID:            uid,
					Type:              "SYSTEM_ALERT",
					Title:             "New Form Available",
					Body:              fmt.Sprintf(`The form %q is now available for you to fill out.`, form.Title),
					PreferenceGate:    "push_enabled",
					IdempotencyString: form.ID.String() + "_" + uid.String() + "_FORM_RELEASE",
					Metadata: map[string]any{
						"schema_version": 1,
						"routing": map[string]any{
							"target":   "EventForm",
							"fallback": "Home",
							"params":   map[string]any{"eventId": form.EventID.String(), "formId": form.ID.String()},
						},
						"entity_ids": map[string]any{"event_id": form.EventID.String()},
					},
				}); nErr != nil {
					if logger != nil {
						logger.WarnContext(ctx, "failed to enqueue form release notification", slog.String("form_id", form.ID.String()), slog.String("error", nErr.Error()))
					}
					continue
				}
				enqueued++
			}
		}
		return nil
	})
	return enqueued, err
}

// RunRateLimitOverridesPurge deletes expired rate_limit_overrides rows.
func RunRateLimitOverridesPurge(ctx context.Context, q *sqlc.Queries) (int64, error) {
	return q.PurgeExpiredRateLimitOverrides(ctx)
}

// RunAuthEventsRetention purges auth_events older than retentionDays in bounded batches (<= 10 x 500).
func RunAuthEventsRetention(ctx context.Context, q *sqlc.Queries, retentionDays int) (int64, error) {
	cutoff := time.Now().UTC().Add(-time.Duration(retentionDays) * 24 * time.Hour)
	var total int64
	const batchSize = int32(500)
	const maxBatches = 10
	for i := 0; i < maxBatches; i++ {
		n, err := q.PurgeExpiredAuthEventsBatch(ctx, sqlc.PurgeExpiredAuthEventsBatchParams{
			CreatedAt: cutoff,
			Limit:     batchSize,
		})
		if err != nil {
			return total, err
		}
		total += n
		if n < int64(batchSize) {
			break
		}
	}
	return total, nil
}

// RunNotificationJobsRetention purges COMPLETED/ARCHIVED notification_jobs older than retentionDays in bounded batches.
func RunNotificationJobsRetention(ctx context.Context, q *sqlc.Queries, retentionDays, batchSize int) (int64, error) {
	if batchSize <= 0 {
		batchSize = 500
	}
	cutoff := time.Now().UTC().Add(-time.Duration(retentionDays) * 24 * time.Hour)
	var total int64
	for {
		n, err := q.PurgeExpiredNotificationJobsBatch(ctx, sqlc.PurgeExpiredNotificationJobsBatchParams{
			UpdatedAt: cutoff,
			Limit:     int32(batchSize),
		})
		if err != nil {
			return total, err
		}
		total += n
		if n < int64(batchSize) {
			break
		}
	}
	return total, nil
}
