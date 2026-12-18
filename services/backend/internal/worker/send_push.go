package worker

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
	"github.com/nst-sdc/nst--events/services/backend/internal/worker/expo"
)

func (w *Worker) executePush(ctx context.Context, job claimedJob) error {
	q := w.queries()

	exists, err := q.WorkerUserExists(ctx, job.UserUUID)
	if err != nil {
		return w.handleTransientError(ctx, job, "user lookup failed: "+err.Error())
	}
	if !exists {
		return w.handleArchived(ctx, job, "User "+job.UserUUID.String()+" deleted")
	}

	tokens, err := q.ListUserPushTokens(ctx, job.UserUUID)
	if err != nil {
		return w.handleTransientError(ctx, job, "push token lookup failed: "+err.Error())
	}
	if len(tokens) == 0 {
		w.metrics.JobsProcessedTotal.WithLabelValues("COMPLETED", job.Payload.JobType).Inc()
		return q.CompleteNotificationJob(ctx, job.ID)
	}

	messages := make([]expo.PushMessage, 0, len(tokens))
	for _, tok := range tokens {
		messages = append(messages, expo.PushMessage{
			To:    tok,
			Sound: "default",
			Title: job.Payload.Title,
			Body:  job.Payload.Body,
			Data:  job.Payload.Metadata,
		})
	}

	chunks := w.expoClient.ChunkMessages(messages)
	ticketMap := make(map[string]string, len(tokens))
	var transientErrors []string
	var permanentErrors []string
	var failedChunkTokens []string
	var invalidTokens int

	for _, chunk := range chunks {
		tickets, sendErr := w.expoClient.SendChunk(ctx, chunk)
		if sendErr != nil {
			if errors.Is(sendErr, expo.ErrInvalidCredentials) {
				w.metrics.ExpoAPIErrorsTotal.WithLabelValues("InvalidCredentials").Inc()
				permanentErrors = append(permanentErrors, "InvalidCredentials")
				continue
			}
			w.metrics.ExpoAPIErrorsTotal.WithLabelValues("network_timeout").Inc()
			transientErrors = append(transientErrors, sendErr.Error())
			for _, m := range chunk {
				failedChunkTokens = append(failedChunkTokens, m.To)
			}
			continue
		}

		for i, ticket := range tickets {
			if i >= len(chunk) {
				break
			}
			token := chunk[i].To
			if ticket.Status == "ok" && ticket.ID != "" {
				ticketMap[ticket.ID] = token
				continue
			}
			errCode := "Unknown"
			if ticket.Details != nil && ticket.Details.Error != "" {
				errCode = ticket.Details.Error
			}
			w.metrics.ExpoAPIErrorsTotal.WithLabelValues(errCode).Inc()

			switch errCode {
			case "DeviceNotRegistered":
				invalidTokens++
				if dErr := q.DeletePushTokenByValue(ctx, token); dErr != nil && w.logger != nil {
					w.logger.WarnContext(ctx, "failed to purge unregistered push token", slog.String("job_id", job.ID.String()))
				}
			case "MessageTooBig", "InvalidCredentials":
				permanentErrors = append(permanentErrors, errCode)
			default:
				failedChunkTokens = append(failedChunkTokens, token)
				if ticket.Message != "" {
					transientErrors = append(transientErrors, ticket.Message)
				} else {
					transientErrors = append(transientErrors, errCode)
				}
			}
		}
	}

	if len(ticketMap) > 0 {
		// Partial chunk failure: persist successful tickets for receipt polling AND
		// log/schedule retry only for the failed tokens instead of losing either half.
		if len(failedChunkTokens) > 0 && w.logger != nil {
			w.logger.WarnContext(ctx, "partial expo push chunk failure; preserving successful tickets",
				slog.String("job_id", job.ID.String()),
				slog.Int("succeeded_tickets", len(ticketMap)),
				slog.Int("failed_tokens", len(failedChunkTokens)),
			)
		}
		ticketsRaw, mErr := json.Marshal(ticketMap)
		if mErr != nil {
			return mErr
		}
		delay := time.Duration(w.cfg.ExpoReceiptDelayMinutes) * time.Minute
		return q.SetNotificationJobWaitingForReceipts(ctx, sqlc.SetNotificationJobWaitingForReceiptsParams{
			ID:           job.ID,
			AttemptCount: job.AttemptCount,
			Column3:      string(ticketsRaw),
			Column4:      delay.Milliseconds(),
		})
	}

	if len(permanentErrors) > 0 {
		return w.handlePermanentError(ctx, job, strings.Join(permanentErrors, ", "))
	}

	if invalidTokens > 0 && invalidTokens == len(tokens) {
		return w.handlePermanentError(ctx, job, "DeviceNotRegistered: All registered devices are invalid")
	}
	if len(transientErrors) > 0 {
		return w.handleTransientError(ctx, job, strings.Join(transientErrors, ", "))
	}
	return w.handlePermanentError(ctx, job, "Unknown failure: No tickets accepted and no errors returned.")
}
