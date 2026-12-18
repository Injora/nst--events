// Package realtime provides PostgreSQL LISTEN/NOTIFY cross-replica event
// propagation, reference-counted channel subscriptions, and bounded-buffer
// SSE fan-out.
package realtime

import (
	"strings"

	"github.com/google/uuid"
)

const (
	// StreamTypeEventLive is the low-cardinality metric label for event streams.
	StreamTypeEventLive = "event_live"
	// StreamTypeNotificationsLive is the low-cardinality metric label for notification streams.
	StreamTypeNotificationsLive = "notifications_live"
)

// BuildEventChannel constructs the canonical PostgreSQL LISTEN channel for an event UUID.
func BuildEventChannel(eventID uuid.UUID) string {
	return "event_" + strings.ToLower(eventID.String()) + "_live"
}

// BuildUserNotificationChannel constructs the canonical PostgreSQL LISTEN channel for a user UUID.
func BuildUserNotificationChannel(userID uuid.UUID) string {
	return "user_" + strings.ToLower(userID.String()) + "_notifications_live"
}

// StreamTypeForChannel returns the low-cardinality metric label for a canonical channel name.
func StreamTypeForChannel(channel string) string {
	if strings.HasPrefix(channel, "user_") && strings.HasSuffix(channel, "_notifications_live") {
		return StreamTypeNotificationsLive
	}
	return StreamTypeEventLive
}
