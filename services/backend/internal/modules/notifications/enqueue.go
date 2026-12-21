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

	return pgx.BeginFunc(ctx, tx, func(inner pgx.Tx) error {
		var originalUID string
		if err := inner.QueryRow(ctx, "SELECT COALESCE(current_setting('app.user_id', true), '')").Scan(&originalUID); err != nil {
			return fmt.Errorf("read caller: %w", err)
		}
		if err := enqueueRecipient(ctx, inner, p, metaJSON); err != nil {
			return err
		}
		if _, err := inner.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", originalUID); err != nil {
			return fmt.Errorf("restore caller: %w", err)
		}
		return nil
	})
}

func enqueueRecipient(ctx context.Context, tx pgx.Tx, p EnqueueParams, metaJSON string) error {
	if _, err := tx.Exec(ctx, "SELECT set_config('app.user_id', $1, true)", p.UserID.String()); err != nil {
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
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5::text::jsonb, $6, now())
		ON CONFLICT (idempotency_key) DO NOTHING
		RETURNING id
	`, p.UserID, p.Title, p.Body, p.Type, metaJSON, idemKey).Scan(&notifID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	if notifID != uuid.Nil {
		if _, err := tx.Exec(ctx, `SELECT pg_notify('user_'||$1::text||'_notifications_live',
			json_build_object('type','NOTIFICATION_CREATED','notification',json_build_object('id',$2::text,'type',$3::text))::text)`, p.UserID.String(), notifID.String(), p.Type); err != nil {
			return fmt.Errorf("publish notification: %w", err)
		}
	}
	if notifID != uuid.Nil && pushEnabled {
		_, jErr := tx.Exec(ctx, `
			INSERT INTO notification_jobs (id, status, priority, payload, idempotency_key, available_at, updated_at)
			VALUES (gen_random_uuid(), 'PENDING', $1, jsonb_build_object('version',1,'job_type','SEND_PUSH',
				'notification_id',$2::text,'user_id',$4::text,'title',$5::text,'body',$6::text,'metadata',$7::text::jsonb,'notification_type',$8::text), $3, now(), now())
			ON CONFLICT (idempotency_key) DO NOTHING
		`, p.Priority, notifID.String(), "job:"+idemKey, p.UserID.String(), p.Title, p.Body, metaJSON, p.Type)
		if jErr != nil {
			return jErr
		}
	}

	return nil
}
