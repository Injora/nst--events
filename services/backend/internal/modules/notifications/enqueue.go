package notifications

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// EnqueueParams mirrors @nst/shared enqueueNotification parameters.
type EnqueueParams struct {
	UserID            uuid.UUID
	Type              string
	Title             string
	Body              string
	Metadata          map[string]any
	PreferenceGate    string // "bypass", "push_enabled", "club_announcements", "event_reminders", "attendance_alerts"
	Priority          string // "NORMAL" or "HIGH"
	IdempotencyString string
}

// Enqueue inserts an idempotent notification and optional push job, preserving/restoring app.user_id.
func Enqueue(ctx context.Context, tx pgx.Tx, p EnqueueParams) error {
	if p.UserID == uuid.Nil {
		return errors.New("notifications: recipient userID is required")
	}
	if p.Priority == "" {
		p.Priority = "NORMAL"
	}
	metaJSON := "{}"
	if p.Metadata != nil {
		raw, err := json.Marshal(p.Metadata)
		if err != nil {
			return fmt.Errorf("notifications: marshal metadata: %w", err)
		}
		metaJSON = string(raw)
	}

	var originalUID string
	_ = tx.QueryRow(ctx, "SELECT COALESCE(current_setting('app.user_id', true), '')").Scan(&originalUID)

	if _, err := tx.Exec(ctx, "SAVEPOINT nst_enqueue_notif"); err != nil {
		return err
	}
	restore := func() {
		_, _ = tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", originalUID)
	}

	if _, err := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", p.UserID.String()); err != nil {
		_, _ = tx.Exec(ctx, "ROLLBACK TO SAVEPOINT nst_enqueue_notif")
		restore()
		return err
	}

	pushEnabled := true
	if p.PreferenceGate != "bypass" && p.PreferenceGate != "" {
		var pEnabled, eRem, cAnn, aAlt bool
		err := tx.QueryRow(
			ctx,
			"SELECT push_enabled, event_reminders, club_announcements, attendance_alerts FROM notification_preferences WHERE user_id = $1 LIMIT 1",
			p.UserID,
		).Scan(&pEnabled, &eRem, &cAnn, &aAlt)
		if err == nil {
			if !pEnabled {
				pushEnabled = false
			} else {
				switch p.PreferenceGate {
				case "club_announcements":
					pushEnabled = cAnn
				case "event_reminders":
					pushEnabled = eRem
				case "attendance_alerts":
					pushEnabled = aAlt
				case "push_enabled":
					pushEnabled = pEnabled
				}
			}
		} else if !errors.Is(err, pgx.ErrNoRows) {
			_, _ = tx.Exec(ctx, "ROLLBACK TO SAVEPOINT nst_enqueue_notif")
			restore()
			return err
		}
	}

	scoped := p.IdempotencyString
	if !strings.Contains(scoped, p.UserID.String()) {
		scoped = p.UserID.String() + ":" + scoped
	}
	sum := sha256.Sum256([]byte(scoped))
	idemKey := hex.EncodeToString(sum[:])

	var notifID uuid.UUID
	err := tx.QueryRow(ctx, `
		INSERT INTO notifications (id, user_id, title, body, type, metadata, idempotency_key, created_at)
		VALUES (gen_random_uuid(), $1, $2, $3, $4::"NotificationType", $5::text::jsonb, $6, now())
		ON CONFLICT (idempotency_key) DO NOTHING
		RETURNING id
	`, p.UserID, p.Title, p.Body, p.Type, metaJSON, idemKey).Scan(&notifID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		_, _ = tx.Exec(ctx, "ROLLBACK TO SAVEPOINT nst_enqueue_notif")
		restore()
		return err
	}

	if notifID != uuid.Nil && pushEnabled {
		_, jErr := tx.Exec(ctx, `
			INSERT INTO notification_jobs (id, status, priority, payload, idempotency_key, next_run_at, updated_at)
			VALUES (gen_random_uuid(), 'PENDING', $1, $2::text::jsonb, $3, now(), now())
			ON CONFLICT (idempotency_key) DO NOTHING
		`, p.Priority, `{"notification_id":"`+notifID.String()+`","user_id":"`+p.UserID.String()+`"}`, "job:"+idemKey)
		if jErr != nil {
			_, _ = tx.Exec(ctx, "ROLLBACK TO SAVEPOINT nst_enqueue_notif")
			restore()
			return jErr
		}
	}

	_, _ = tx.Exec(ctx, "RELEASE SAVEPOINT nst_enqueue_notif")
	restore()
	return nil
}
