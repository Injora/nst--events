package worker

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/nst-sdc/nst--events/services/backend/internal/config"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
)

func TestDispatchRowRecoversPanicWithoutCrashingWorkerL9(t *testing.T) {
	t.Parallel()

	w := New(config.WorkerConfig{
		WorkerBatchSize:   10,
		WorkerConcurrency: 2,
	}, nil, nil)
	// Leaving pool nil inside executePush will panic if reached, verifying dispatchRow's recover().
	row := sqlc.ClaimNotificationJobsRow{
		ID:          uuid.New(),
		Status:      "PENDING",
		Payload:     `{"job_type":"SEND_PUSH","user_id":"` + uuid.NewString() + `"}`,
		MaxAttempts: 3,
	}

	// Must not panic out of dispatchRow.
	w.dispatchRow(context.Background(), row)
}
