package worker

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
)

type jobPayload struct {
	NotificationType string         `json:"notification_type"`
	JobType          string         `json:"job_type"`
	UserID           string         `json:"user_id"`
	NotificationID   string         `json:"notification_id"`
	Title            string         `json:"title"`
	Body             string         `json:"body"`
	Metadata         map[string]any `json:"metadata"`
}

// Partial sends checkpoint both halves in ticket_ids. Receipt polling still uses the legacy flat map.
type partialDelivery struct {
	Tickets     map[string]string `json:"tickets"`
	RetryTokens []string          `json:"retry_tokens"`
}

type claimedJob struct {
	RetryTokens    []string
	ID             uuid.UUID
	Status         string
	Payload        jobPayload
	UserUUID       uuid.UUID
	NotificationID *uuid.UUID
	AttemptCount   int32
	MaxAttempts    int32
	TicketIDs      map[string]string
}

// CalculateBackoff returns the retry delay matching Node retry.ts (30s, 2m, 10m cap).
func CalculateBackoff(attemptCount int32) time.Duration {
	switch attemptCount {
	case 1:
		return 30 * time.Second
	case 2:
		return 2 * time.Minute
	default:
		return 10 * time.Minute
	}
}

func (w *Worker) handleTransientError(ctx context.Context, job claimedJob, errMsg string) error {
	newAttempt := job.AttemptCount + 1
	if int(newAttempt) > w.cfg.WorkerMaxRetries {
		return w.handleDeadLetter(ctx, job, errMsg)
	}
	backoff := CalculateBackoff(newAttempt)
	if w.logger != nil {
		w.logger.WarnContext(ctx, "job transient failure; scheduling retry",
			slog.String("job_id", job.ID.String()),
			slog.Int("attempt_count", int(newAttempt)),
			slog.Duration("backoff", backoff),
			slog.String("reason", errMsg),
		)
	}
	if w.pool == nil {
		return errors.New("worker: database pool is not initialized")
	}
	return w.queries().SetNotificationJobRetryPending(ctx, sqlc.SetNotificationJobRetryPendingParams{
		ID:           job.ID,
		AttemptCount: newAttempt,
		Column3:      backoff.Milliseconds(),
		LastError:    pgtype.Text{String: errMsg, Valid: true},
	})
}

func (w *Worker) handlePermanentError(ctx context.Context, job claimedJob, errMsg string) error {
	if w.logger != nil {
		w.logger.ErrorContext(ctx, "job permanent failure",
			slog.String("job_id", job.ID.String()),
			slog.String("reason", errMsg),
		)
	}
	w.metrics.JobsProcessedTotal.WithLabelValues("FAILED", job.Payload.JobType).Inc()
	if w.pool == nil {
		return errors.New("worker: database pool is not initialized")
	}
	if err := w.queries().FailNotificationJobPermanent(ctx, sqlc.FailNotificationJobPermanentParams{
		ID:        job.ID,
		LastError: pgtype.Text{String: errMsg, Valid: true},
	}); err != nil {
		return err
	}
	return w.stampNotificationFailed(ctx, job, errMsg)
}

func (w *Worker) handleArchived(ctx context.Context, job claimedJob, reason string) error {
	if w.logger != nil {
		w.logger.InfoContext(ctx, "job archived",
			slog.String("job_id", job.ID.String()),
			slog.String("reason", reason),
		)
	}
	w.metrics.JobsProcessedTotal.WithLabelValues("ARCHIVED", job.Payload.JobType).Inc()
	if w.pool == nil {
		return errors.New("worker: database pool is not initialized")
	}
	return w.queries().ArchiveNotificationJob(ctx, sqlc.ArchiveNotificationJobParams{
		ID:        job.ID,
		LastError: pgtype.Text{String: reason, Valid: true},
	})
}

func (w *Worker) handleDeadLetter(ctx context.Context, job claimedJob, errMsg string) error {
	if w.logger != nil {
		w.logger.ErrorContext(ctx, "job moved to DEAD_LETTER",
			slog.String("job_id", job.ID.String()),
			slog.String("reason", errMsg),
		)
	}
	jobType := job.Payload.JobType
	if jobType == "" {
		jobType = "unknown"
	}
	w.metrics.JobsProcessedTotal.WithLabelValues("DEAD_LETTER", jobType).Inc()
	if w.pool == nil {
		return errors.New("worker: database pool is not initialized")
	}
	if err := w.queries().DeadLetterNotificationJob(ctx, sqlc.DeadLetterNotificationJobParams{
		ID:        job.ID,
		LastError: pgtype.Text{String: errMsg, Valid: true},
	}); err != nil {
		return err
	}
	return w.stampNotificationFailed(ctx, job, errMsg)
}

func (w *Worker) stampNotificationFailed(ctx context.Context, job claimedJob, errMsg string) error {
	if job.NotificationID == nil {
		return nil
	}
	return w.queries().MarkNotificationDeliveryFailed(ctx, sqlc.MarkNotificationDeliveryFailedParams{
		ID:            *job.NotificationID,
		DeliveryError: pgtype.Text{String: errMsg, Valid: true},
	})
}

func decodeClaimedJob(row sqlc.ClaimNotificationJobsRow) (claimedJob, error) {
	job := claimedJob{
		ID:           row.ID,
		Status:       row.Status,
		AttemptCount: row.AttemptCount,
		MaxAttempts:  row.MaxAttempts,
	}
	if err := json.Unmarshal([]byte(row.Payload), &job.Payload); err != nil {
		return job, err
	}
	uid, err := uuid.Parse(job.Payload.UserID)
	if err != nil {
		return job, err
	}
	job.UserUUID = uid
	if job.Payload.NotificationID != "" {
		if nid, nErr := uuid.Parse(job.Payload.NotificationID); nErr == nil {
			job.NotificationID = &nid
		}
	}
	if s, ok := row.TicketIds.(string); ok && s != "" {
		if err := json.Unmarshal([]byte(s), &job.TicketIDs); err != nil {
			var partial partialDelivery
			if err := json.Unmarshal([]byte(s), &partial); err != nil {
				return job, err
			}
			if len(partial.Tickets) == 0 || len(partial.RetryTokens) == 0 {
				return job, errors.New("invalid partial delivery checkpoint")
			}
			job.TicketIDs, job.RetryTokens = partial.Tickets, partial.RetryTokens
		}
	}
	return job, nil
}
