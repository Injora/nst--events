package worker

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"

	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/worker/expo"
)

func (w *Worker) executeReceiptPolling(ctx context.Context, job claimedJob) error {
	q := w.queries()
	if len(job.TicketIDs) == 0 {
		return w.completeReceiptJob(ctx, job)
	}

	ticketIDs := make([]string, 0, len(job.TicketIDs))
	for tid := range job.TicketIDs {
		ticketIDs = append(ticketIDs, tid)
	}

	chunks := w.expoClient.ChunkReceiptIDs(ticketIDs)
	var confirmedCount int
	var permanentErrors []string
	var transientErrors []string
	pendingTickets := make(map[string]string, len(job.TicketIDs))

	for _, chunk := range chunks {
		receipts, rErr := w.expoClient.GetReceipts(ctx, chunk)
		if rErr != nil {
			if errors.Is(rErr, expo.ErrInvalidCredentials) {
				w.metrics.ExpoAPIErrorsTotal.WithLabelValues("InvalidCredentials").Inc()
				permanentErrors = append(permanentErrors, "InvalidCredentials")
				continue
			}
			w.metrics.ExpoAPIErrorsTotal.WithLabelValues("network_timeout").Inc()
			for _, tid := range chunk {
				pendingTickets[tid] = job.TicketIDs[tid]
			}
			transientErrors = append(transientErrors, rErr.Error())
			continue
		}

		for _, tid := range chunk {
			tok := job.TicketIDs[tid]
			rec, ok := receipts[tid]
			if !ok {
				pendingTickets[tid] = tok
				continue
			}
			if rec.Status == "ok" {
				confirmedCount++
				continue
			}
			errCode := "Unknown"
			if rec.Details != nil && rec.Details.Error != "" {
				errCode = rec.Details.Error
			}
			w.metrics.ExpoAPIErrorsTotal.WithLabelValues(errCode).Inc()

			switch errCode {
			case "DeviceNotRegistered":
				if tok != "" {
					if dErr := q.DeletePushTokenByValue(ctx, tok); dErr != nil && w.logger != nil {
						w.logger.WarnContext(ctx, "failed to purge unregistered push token from receipt", slog.String("job_id", job.ID.String()))
					}
				}
				permanentErrors = append(permanentErrors, errCode)
			case "MessageTooBig", "InvalidCredentials":
				permanentErrors = append(permanentErrors, errCode)
			default:
				transientErrors = append(transientErrors, errCode)
				pendingTickets[tid] = tok
			}
		}
	}

	if confirmedCount > 0 && job.NotificationID != nil {
		if err := q.MarkNotificationDelivered(ctx, *job.NotificationID); err != nil && w.logger != nil {
			w.logger.WarnContext(ctx, "failed to stamp delivered_at", slog.String("job_id", job.ID.String()), slog.String("error", err.Error()))
		}
	}

	hasAnyDelivery := confirmedCount > 0
	if !hasAnyDelivery && job.NotificationID != nil {
		if delivered, err := q.IsNotificationDelivered(ctx, *job.NotificationID); err == nil {
			if b, ok := delivered.(bool); ok && b {
				hasAnyDelivery = true
			}
		}
	}

	if len(pendingTickets) > 0 || len(transientErrors) > 0 {
		newAttempt := job.AttemptCount + 1
		if int(newAttempt) > w.cfg.WorkerMaxRetries {
			if hasAnyDelivery {
				return w.completeReceiptJob(ctx, job)
			}
			return w.handleDeadLetter(ctx, job, "Receipt polling attempts exhausted: "+strings.Join(transientErrors, ", "))
		}
		backoff := CalculateBackoff(newAttempt)
		updated := pendingTickets
		if len(updated) == 0 {
			updated = job.TicketIDs
		}
		ticketsRaw, mErr := json.Marshal(updated)
		if mErr != nil {
			return mErr
		}
		return q.SetNotificationJobWaitingForReceipts(ctx, sqlc.SetNotificationJobWaitingForReceiptsParams{
			ID:           job.ID,
			AttemptCount: newAttempt,
			Column3:      string(ticketsRaw),
			Column4:      backoff.Milliseconds(),
		})
	}

	if hasAnyDelivery {
		return w.completeReceiptJob(ctx, job)
	}

	reason := strings.Join(permanentErrors, ", ")
	if reason == "" {
		reason = "All receipts failed permanently"
	}
	return w.handlePermanentError(ctx, job, reason)
}

func (w *Worker) completeReceiptJob(ctx context.Context, job claimedJob) error {
	w.metrics.JobsProcessedTotal.WithLabelValues("COMPLETED", job.Payload.JobType).Inc()
	if w.pool == nil {
		return errors.New("worker: database pool is not initialized")
	}
	if err := w.queries().CompleteNotificationJob(ctx, job.ID); err != nil {
		return err
	}
	if job.NotificationID != nil {
		return w.queries().MarkNotificationDelivered(ctx, *job.NotificationID)
	}
	return nil
}
