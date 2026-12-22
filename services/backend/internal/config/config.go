// Package config loads and validates runtime configuration for NST-Events Go services.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

const defaultIPPepper = "nst-events-auth-ip-pepper-default-salt"

// Config holds validated API runtime configuration.
type Config struct {
	NodeEnv                      string
	Port                         int
	DatabaseURL                  string
	DirectDatabaseURL            string
	JWTSecret                    string
	JWTIssuer                    string
	JWTAudience                  string
	JWTAllowLegacyIssuerless     bool
	JWTLegacyIssuerlessUntil     *time.Time
	CookieSecret                 string
	GoogleClientID               string
	GoogleClientSecret           string
	GoogleCallbackURL            string
	AllowedEmailDomains          []string
	AllowedOrigins               []string
	WebAppURL                    string
	AllowInsecureCookiesLocal    bool
	EnableStoreReviewerLogin     bool
	CampusCIDRBlocks             string
	MinAppVersion                string
	AuthEventsIPPepper           string
	MetricsToken                 string
	RateLimitReplicas            int
	RateLimitWindowSeconds       int
	RateLimitUserMax             int
	RateLimitUnauthMax           int
	TOTPWindowSeconds            int
	AttendanceOfflineSyncEnabled bool
	SSEHeartbeatInterval         time.Duration
	SSEMaxPendingEvents          int
	SSEMaxConnections            int
	SSEMaxConnectionsPerUser     int
	DBMaxConns                   int32
	SSERevalidationInterval      time.Duration
	SSEReconnectMaxBackoff       time.Duration
	SMTPAddr                     string
	SMTPFrom                     *mail.Address
	TekronDevAdminID             uuid.UUID
}

// LogValue redacts all sensitive credentials and tokens when Config is logged.
func (c Config) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("node_env", c.NodeEnv),
		slog.Int("port", c.Port),
		slog.String("database_url", "[REDACTED]"),
		slog.String("direct_database_url", "[REDACTED]"),
		slog.String("jwt_secret", "[REDACTED]"),
		slog.String("cookie_secret", "[REDACTED]"),
		slog.String("google_client_secret", "[REDACTED]"),
		slog.String("auth_events_ip_pepper", "[REDACTED]"),
		slog.String("metrics_token", "[REDACTED]"),
		slog.String("min_app_version", c.MinAppVersion),
		slog.Int("rate_limit_replicas", c.RateLimitReplicas),
		slog.Int("totp_window_seconds", c.TOTPWindowSeconds),
		slog.Bool("attendance_offline_sync_enabled", c.AttendanceOfflineSyncEnabled),
	)
}

// Load loads configuration from os.Getenv and enforces production invariants.
func Load() (Config, error) {
	return LoadFromEnv(os.Getenv)
}

// LoadFromEnv loads configuration from the supplied environment lookup function.
func LoadFromEnv(getenv func(string) string) (Config, error) {
	nodeEnv := strings.TrimSpace(getenv("NODE_ENV"))
	if nodeEnv == "" {
		nodeEnv = "development"
	}
	switch nodeEnv {
	case "development", "production", "test":
	default:
		return Config{}, fmt.Errorf("config: invalid NODE_ENV %q (must be development, production, or test)", nodeEnv)
	}

	port := 3001
	if raw := strings.TrimSpace(getenv("PORT")); raw != "" {
		p, err := strconv.Atoi(raw)
		if err != nil || p <= 0 || p > 65535 {
			return Config{}, fmt.Errorf("config: invalid PORT %q", raw)
		}
		port = p
	}

	dbURL := strings.TrimSpace(getenv("DATABASE_URL"))
	if err := validateURL("DATABASE_URL", dbURL); err != nil {
		return Config{}, err
	}

	directDBURL := strings.TrimSpace(getenv("DIRECT_DATABASE_URL"))
	if directDBURL != "" {
		if err := validateURL("DIRECT_DATABASE_URL", directDBURL); err != nil {
			return Config{}, err
		}
	}

	jwtSecret := getenv("JWT_SECRET")
	if len(jwtSecret) < 32 {
		return Config{}, errors.New("config: JWT_SECRET must be at least 32 characters long")
	}

	cookieSecret := getenv("COOKIE_SECRET")
	if len(cookieSecret) < 32 {
		return Config{}, errors.New("config: COOKIE_SECRET must be at least 32 characters long")
	}

	googleClientID := strings.TrimSpace(getenv("GOOGLE_CLIENT_ID"))
	if googleClientID == "" {
		return Config{}, errors.New("config: GOOGLE_CLIENT_ID is required")
	}
	googleClientSecret := strings.TrimSpace(getenv("GOOGLE_CLIENT_SECRET"))
	if googleClientSecret == "" {
		return Config{}, errors.New("config: GOOGLE_CLIENT_SECRET is required")
	}
	googleCallbackURL := strings.TrimSpace(getenv("GOOGLE_CALLBACK_URL"))
	if err := validateURL("GOOGLE_CALLBACK_URL", googleCallbackURL); err != nil {
		return Config{}, err
	}

	webAppURL := strings.TrimSpace(getenv("WEB_APP_URL"))
	if webAppURL == "" {
		webAppURL = "http://localhost:3000"
	}
	if err := validateURL("WEB_APP_URL", webAppURL); err != nil {
		return Config{}, err
	}

	minAppVersion := strings.TrimSpace(getenv("MIN_APP_VERSION"))
	if minAppVersion == "" {
		minAppVersion = "1.0.0"
	}

	ipPepper := getenv("AUTH_EVENTS_IP_PEPPER")
	if strings.TrimSpace(ipPepper) == "" {
		return Config{}, errors.New("config: AUTH_EVENTS_IP_PEPPER is required")
	}

	jwtIssuer := strings.TrimSpace(getenv("JWT_ISSUER"))
	if jwtIssuer == "" {
		jwtIssuer = "nst-events-api"
	}
	jwtAudience := strings.TrimSpace(getenv("JWT_AUDIENCE"))
	if jwtAudience == "" {
		jwtAudience = "nst-events-clients"
	}

	var jwtLegacyUntil *time.Time
	if rawUntil := strings.TrimSpace(getenv("JWT_LEGACY_ISSUERLESS_UNTIL")); rawUntil != "" {
		parsedUntil, pErr := time.Parse(time.RFC3339, rawUntil)
		if pErr != nil {
			return Config{}, fmt.Errorf("config: JWT_LEGACY_ISSUERLESS_UNTIL must be RFC3339: %w", pErr)
		}
		utcUntil := parsedUntil.UTC()
		jwtLegacyUntil = &utcUntil
	}

	smtpAddr := strings.TrimSpace(getenv("SMTP_ADDR"))
	if smtpAddr == "" && nodeEnv == "development" {
		smtpAddr = "localhost:1025"
	}
	rawSMTPFrom := strings.TrimSpace(getenv("SMTP_FROM"))
	if rawSMTPFrom == "" {
		rawSMTPFrom = "Tekron 3.0 <tekron@localhost>"
	}
	smtpFrom, err := mail.ParseAddress(rawSMTPFrom)
	if err != nil {
		return Config{}, fmt.Errorf("config: invalid SMTP_FROM: %w", err)
	}

	var tekronDevAdminID uuid.UUID
	if raw := strings.TrimSpace(getenv("TEKRON_DEV_ADMIN_ID")); raw != "" {
		if nodeEnv != "development" {
			return Config{}, errors.New("config: [STARTUP_VALIDATION_FAILED] TEKRON_DEV_ADMIN_ID is only allowed when NODE_ENV=development")
		}
		if tekronDevAdminID, err = uuid.Parse(raw); err != nil {
			return Config{}, fmt.Errorf("config: invalid TEKRON_DEV_ADMIN_ID: %w", err)
		}
	}

	cfg := Config{
		NodeEnv:                      nodeEnv,
		Port:                         port,
		DatabaseURL:                  dbURL,
		DirectDatabaseURL:            directDBURL,
		JWTSecret:                    jwtSecret,
		JWTIssuer:                    jwtIssuer,
		JWTAudience:                  jwtAudience,
		JWTAllowLegacyIssuerless:     parseBool(getenv("JWT_ALLOW_LEGACY_ISSUERLESS"), nodeEnv != "production"),
		JWTLegacyIssuerlessUntil:     jwtLegacyUntil,
		CookieSecret:                 cookieSecret,
		GoogleClientID:               googleClientID,
		GoogleClientSecret:           googleClientSecret,
		GoogleCallbackURL:            googleCallbackURL,
		AllowedEmailDomains:          splitCSV(getenv("ALLOWED_EMAIL_DOMAINS"), []string{"adypu.edu.in", "newtonschool.co"}),
		AllowedOrigins:               splitCSV(getenv("ALLOWED_ORIGINS"), []string{"http://localhost:3000", "http://localhost:3001"}),
		WebAppURL:                    webAppURL,
		AllowInsecureCookiesLocal:    parseBool(getenv("ALLOW_INSECURE_COOKIES_LOCAL_DEV"), false),
		EnableStoreReviewerLogin:     parseBool(getenv("ENABLE_STORE_REVIEWER_LOGIN"), false),
		CampusCIDRBlocks:             campusCIDRs(getenv),
		MinAppVersion:                minAppVersion,
		AuthEventsIPPepper:           ipPepper,
		MetricsToken:                 strings.TrimSpace(getenv("METRICS_TOKEN")),
		RateLimitReplicas:            parsePositiveInt(getenv("RATE_LIMIT_REPLICAS"), 2),
		RateLimitWindowSeconds:       parsePositiveInt(getenv("RATE_LIMIT_WINDOW_MS"), 15*60*1000) / 1000,
		RateLimitUserMax:             parsePositiveInt(getenv("RATE_LIMIT_USER_MAX"), 2000),
		RateLimitUnauthMax:           parsePositiveInt(getenv("RATE_LIMIT_UNAUTH_MAX"), 2000),
		TOTPWindowSeconds:            parsePositiveInt(getenv("TOTP_WINDOW_SECONDS"), 30),
		AttendanceOfflineSyncEnabled: parseBool(getenv("ATTENDANCE_OFFLINE_SYNC_ENABLED"), false),
		SSEHeartbeatInterval:         time.Duration(parsePositiveInt(getenv("SSE_HEARTBEAT_INTERVAL_MS"), 30_000)) * time.Millisecond,
		SSEMaxPendingEvents:          parsePositiveInt(getenv("SSE_MAX_PENDING_EVENTS"), 32),
		SSEMaxConnections:            parseNonNegativeInt(getenv("SSE_MAX_CONNECTIONS"), 2000),
		SSEMaxConnectionsPerUser:     parseNonNegativeInt(getenv("SSE_MAX_CONNECTIONS_PER_USER"), 5),
		DBMaxConns:                   int32(parsePositiveInt(getenv("DB_MAX_CONNS"), 20)),
		SSERevalidationInterval:      time.Duration(parsePositiveInt(getenv("SSE_REVALIDATION_INTERVAL_MS"), 60_000)) * time.Millisecond,
		SSEReconnectMaxBackoff:       time.Duration(parsePositiveInt(getenv("SSE_RECONNECT_MAX_BACKOFF_MS"), 30_000)) * time.Millisecond,
		SMTPAddr:                     smtpAddr,
		SMTPFrom:                     smtpFrom,
		TekronDevAdminID:             tekronDevAdminID,
	}

	if cfg.AttendanceOfflineSyncEnabled {
		return Config{}, errors.New("config: [DEC-04] ATTENDANCE_OFFLINE_SYNC_ENABLED=true is unsupported in V1; unverified offline sync is disabled")
	}

	if err := AssertProductionConfig(cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func looksLikePlaceholderSecret(val string) bool {
	lower := strings.ToLower(strings.TrimSpace(val))
	if lower == "" {
		return true
	}
	for _, marker := range []string{"change-me", "changeme", "dev-secret", "example-secret", "placeholder", "supersecret"} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

// AssertProductionConfig halts startup when production security invariants are violated.
func AssertProductionConfig(cfg Config) error {
	if cfg.NodeEnv != "production" {
		return nil
	}
	if looksLikePlaceholderSecret(cfg.JWTSecret) {
		return errors.New("config: [STARTUP_VALIDATION_FAILED] JWT_SECRET must not use a placeholder value in production")
	}
	if looksLikePlaceholderSecret(cfg.CookieSecret) {
		return errors.New("config: [STARTUP_VALIDATION_FAILED] COOKIE_SECRET must not use a placeholder value in production")
	}
	if strings.TrimSpace(cfg.AuthEventsIPPepper) == "" || cfg.AuthEventsIPPepper == defaultIPPepper || looksLikePlaceholderSecret(cfg.AuthEventsIPPepper) {
		return errors.New("config: [STARTUP_VALIDATION_FAILED] AUTH_EVENTS_IP_PEPPER must be set and must not equal a committed default/placeholder in production")
	}
	if strings.TrimSpace(cfg.MetricsToken) == "" || looksLikePlaceholderSecret(cfg.MetricsToken) {
		return errors.New("config: [STARTUP_VALIDATION_FAILED] METRICS_TOKEN must be set and must not be a placeholder in production")
	}
	for _, origin := range cfg.AllowedOrigins {
		lower := strings.ToLower(strings.TrimSpace(origin))
		if strings.Contains(lower, "localhost") || strings.Contains(lower, "127.0.0.1") || strings.Contains(lower, "[::1]") {
			return fmt.Errorf("config: [STARTUP_VALIDATION_FAILED] production ALLOWED_ORIGINS must not include loopback origin %q", origin)
		}
	}
	if cfg.AllowInsecureCookiesLocal {
		return errors.New("config: [STARTUP_VALIDATION_FAILED] ALLOW_INSECURE_COOKIES_LOCAL_DEV must not be true in production")
	}
	if cfg.JWTAllowLegacyIssuerless && (cfg.JWTLegacyIssuerlessUntil == nil || cfg.JWTLegacyIssuerlessUntil.IsZero()) {
		return errors.New("config: [STARTUP_VALIDATION_FAILED] JWT_ALLOW_LEGACY_ISSUERLESS=true in production requires JWT_LEGACY_ISSUERLESS_UNTIL (RFC3339 expiry)")
	}
	return nil
}

func validateURL(name, raw string) error {
	if raw == "" {
		return fmt.Errorf("config: %s is required", name)
	}
	u, err := url.ParseRequestURI(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return fmt.Errorf("config: %s must be a valid URL", name)
	}
	return nil
}

func splitCSV(raw string, fallback []string) []string {
	if strings.TrimSpace(raw) == "" {
		out := make([]string, len(fallback))
		copy(out, fallback)
		return out
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		out = make([]string, len(fallback))
		copy(out, fallback)
	}
	return out
}

func parseBool(raw string, fallback bool) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true", "1", "yes":
		return true
	case "false", "0", "no":
		return false
	default:
		return fallback
	}
}

func parsePositiveInt(raw string, fallback int) int {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || v <= 0 {
		return fallback
	}
	return v
}

func parseNonNegativeInt(raw string, fallback int) int {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || v < 0 {
		return fallback
	}
	return v
}

func campusCIDRs(getenv func(string) string) string {
	if v := strings.TrimSpace(getenv("CAMPUS_CIDR_BLOCKS")); v != "" {
		return v
	}
	return strings.TrimSpace(getenv("CAMPUS_EGRESS_CIDRS"))
}
