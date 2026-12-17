package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

// WorkerConfig holds validated runtime configuration for the Go background worker.
type WorkerConfig struct {
	NodeEnv                        string
	Port                           int
	WorkerDatabaseURL              string
	ExpoAccessToken                string
	ExpoBaseURL                    string
	ExpoRequestTimeout             time.Duration
	ExpoReceiptDelayMinutes        int
	ExpoMaxBatchSize               int
	WorkerConcurrency              int
	WorkerPollInterval             time.Duration
	WorkerBatchSize                int
	WorkerMaxRetries               int
	WorkerShutdownTimeout          time.Duration
	AuthEventsRetentionDays        int
	AuthEventsRetentionInterval    time.Duration
	NotificationJobsRetentionDays  int
	NotificationJobsRetentionIntv  time.Duration
	NotificationJobsPurgeBatchSize int
	MetricsToken                   string
}

// LogValue redacts all sensitive credentials and tokens when WorkerConfig is logged.
func (c WorkerConfig) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("node_env", c.NodeEnv),
		slog.Int("port", c.Port),
		slog.String("worker_database_url", "[REDACTED]"),
		slog.String("expo_access_token", "[REDACTED]"),
		slog.String("metrics_token", "[REDACTED]"),
		slog.String("expo_base_url", c.ExpoBaseURL),
		slog.Duration("expo_request_timeout", c.ExpoRequestTimeout),
		slog.Int("expo_receipt_delay_minutes", c.ExpoReceiptDelayMinutes),
		slog.Int("expo_max_batch_size", c.ExpoMaxBatchSize),
		slog.Int("worker_concurrency", c.WorkerConcurrency),
		slog.Duration("worker_poll_interval", c.WorkerPollInterval),
		slog.Int("worker_batch_size", c.WorkerBatchSize),
		slog.Int("worker_max_retries", c.WorkerMaxRetries),
		slog.Duration("worker_shutdown_timeout", c.WorkerShutdownTimeout),
	)
}

// LoadWorker loads worker configuration from os.Getenv.
func LoadWorker() (WorkerConfig, error) {
	return LoadWorkerFromEnv(os.Getenv)
}

// LoadWorkerFromEnv loads and validates worker configuration using the supplied lookup function.
func LoadWorkerFromEnv(getenv func(string) string) (WorkerConfig, error) {
	nodeEnv := strings.TrimSpace(getenv("NODE_ENV"))
	if nodeEnv == "" {
		nodeEnv = "development"
	}
	switch nodeEnv {
	case "development", "production", "test":
	default:
		return WorkerConfig{}, fmt.Errorf("config: invalid NODE_ENV %q", nodeEnv)
	}

	port, err := parsePositiveIntEnv(getenv, "WORKER_PORT", 3002)
	if err != nil {
		return WorkerConfig{}, err
	}
	if port > 65535 {
		return WorkerConfig{}, fmt.Errorf("config: WORKER_PORT %d out of range", port)
	}

	dbURL := strings.TrimSpace(getenv("WORKER_DATABASE_URL"))
	if err := validateURL("WORKER_DATABASE_URL", dbURL); err != nil {
		return WorkerConfig{}, err
	}

	expoToken := strings.TrimSpace(getenv("EXPO_ACCESS_TOKEN"))
	if expoToken == "" {
		return WorkerConfig{}, fmt.Errorf("config: EXPO_ACCESS_TOKEN is required")
	}

	expoBaseURL := strings.TrimSpace(getenv("EXPO_API_BASE_URL"))
	if expoBaseURL == "" {
		expoBaseURL = "https://exp.host/--/api/v2"
	}
	if err := validateURL("EXPO_API_BASE_URL", expoBaseURL); err != nil {
		return WorkerConfig{}, err
	}

	expoTimeoutMs, err := parsePositiveIntEnv(getenv, "EXPO_REQUEST_TIMEOUT_MS", 15000)
	if err != nil {
		return WorkerConfig{}, err
	}
	pollMs, err := parsePositiveIntEnv(getenv, "WORKER_POLL_INTERVAL_MS", 5000)
	if err != nil {
		return WorkerConfig{}, err
	}
	batchSize, err := parsePositiveIntEnv(getenv, "WORKER_BATCH_SIZE", 100)
	if err != nil {
		return WorkerConfig{}, err
	}
	concurrency, err := parsePositiveIntEnv(getenv, "WORKER_CONCURRENCY", 5)
	if err != nil {
		return WorkerConfig{}, err
	}
	maxRetries, err := parseNonNegativeIntEnv(getenv, "WORKER_MAX_RETRIES", 4)
	if err != nil {
		return WorkerConfig{}, err
	}
	shutdownMs, err := parsePositiveIntEnv(getenv, "WORKER_SHUTDOWN_TIMEOUT_MS", 25000)
	if err != nil {
		return WorkerConfig{}, err
	}
	receiptDelayMin, err := parsePositiveIntEnv(getenv, "EXPO_RECEIPT_DELAY_MINUTES", 15)
	if err != nil {
		return WorkerConfig{}, err
	}
	expoMaxBatch, err := parsePositiveIntEnv(getenv, "EXPO_MAX_BATCH_SIZE", 100)
	if err != nil {
		return WorkerConfig{}, err
	}
	if expoMaxBatch > 100 {
		expoMaxBatch = 100
	}
	authRetDays, err := parsePositiveIntEnv(getenv, "AUTH_EVENTS_RETENTION_DAYS", 90)
	if err != nil {
		return WorkerConfig{}, err
	}
	authRetIntvMs, err := parsePositiveIntEnv(getenv, "AUTH_EVENTS_RETENTION_INTERVAL_MS", 3600000)
	if err != nil {
		return WorkerConfig{}, err
	}
	notifRetDays, err := parsePositiveIntEnv(getenv, "NOTIFICATION_JOBS_RETENTION_DAYS", 7)
	if err != nil {
		return WorkerConfig{}, err
	}
	notifRetIntvMs, err := parsePositiveIntEnv(getenv, "NOTIFICATION_JOBS_RETENTION_INTERVAL_MS", 3600000)
	if err != nil {
		return WorkerConfig{}, err
	}
	notifPurgeBatch, err := parsePositiveIntEnv(getenv, "NOTIFICATION_JOBS_PURGE_BATCH_SIZE", 500)
	if err != nil {
		return WorkerConfig{}, err
	}

	metricsToken := strings.TrimSpace(getenv("METRICS_TOKEN"))
	if nodeEnv == "production" && metricsToken == "" {
		return WorkerConfig{}, fmt.Errorf("config: METRICS_TOKEN is required in production")
	}

	return WorkerConfig{
		NodeEnv:                        nodeEnv,
		Port:                           port,
		WorkerDatabaseURL:              dbURL,
		ExpoAccessToken:                expoToken,
		ExpoBaseURL:                    strings.TrimRight(expoBaseURL, "/"),
		ExpoRequestTimeout:             time.Duration(expoTimeoutMs) * time.Millisecond,
		ExpoReceiptDelayMinutes:        receiptDelayMin,
		ExpoMaxBatchSize:               expoMaxBatch,
		WorkerConcurrency:              concurrency,
		WorkerPollInterval:             time.Duration(pollMs) * time.Millisecond,
		WorkerBatchSize:                batchSize,
		WorkerMaxRetries:               maxRetries,
		WorkerShutdownTimeout:          time.Duration(shutdownMs) * time.Millisecond,
		AuthEventsRetentionDays:        authRetDays,
		AuthEventsRetentionInterval:    time.Duration(authRetIntvMs) * time.Millisecond,
		NotificationJobsRetentionDays:  notifRetDays,
		NotificationJobsRetentionIntv:  time.Duration(notifRetIntvMs) * time.Millisecond,
		NotificationJobsPurgeBatchSize: notifPurgeBatch,
		MetricsToken:                   metricsToken,
	}, nil
}

func parsePositiveIntEnv(getenv func(string) string, key string, def int) (int, error) {
	raw := strings.TrimSpace(getenv(key))
	if raw == "" {
		return def, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return 0, fmt.Errorf("config: invalid %s %q (must be > 0)", key, raw)
	}
	return v, nil
}

func parseNonNegativeIntEnv(getenv func(string) string, key string, def int) (int, error) {
	raw := strings.TrimSpace(getenv(key))
	if raw == "" {
		return def, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 0 {
		return 0, fmt.Errorf("config: invalid %s %q (must be >= 0)", key, raw)
	}
	return v, nil
}
