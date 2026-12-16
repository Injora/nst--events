package middleware

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/nst-sdc/nst--events/services/backend/internal/http/problem"
)

var excludedVersionPrefixes = []string{
	"/health",
	"/ready",
	"/metrics",
	"/v1/admin",
	"/v1/dashboard",
	"/auth/google",
	"/auth/callback",
	"/auth/refresh",
	"/auth/logout",
	"/webhooks",
	"/v1/webhooks",
}

// CompareSemver compares two semantic version strings on major.minor.patch.
func CompareSemver(v1, v2 string) int {
	p1 := parseSemver(v1)
	p2 := parseSemver(v2)
	for i := range 3 {
		if p1[i] != p2[i] {
			return p1[i] - p2[i]
		}
	}
	return 0
}

func parseSemver(v string) [3]int {
	cleaned := strings.TrimPrefix(strings.TrimSpace(v), "v")
	if idx := strings.IndexAny(cleaned, "-+"); idx >= 0 {
		cleaned = cleaned[:idx]
	}
	parts := strings.Split(cleaned, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n, err := strconv.Atoi(parts[i])
		if err == nil {
			out[i] = n
		}
	}
	return out
}

// IsExcludedVersionRoute returns true for routes exempt from mobile app version gating.
func IsExcludedVersionRoute(path string) bool {
	if path == "/v1/notifications/live" {
		return true
	}
	if strings.HasPrefix(path, "/v1/events/") && strings.HasSuffix(path, "/live") {
		return true
	}
	for _, prefix := range excludedVersionPrefixes {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}
	return false
}

// AppVersion enforces minimum mobile app version parity, returning 426 Upgrade Required.
func AppVersion(minVersion string, allowedOrigins []string) func(http.Handler) http.Handler {
	normalizedAllowed := make([]string, 0, len(allowedOrigins))
	for _, o := range allowedOrigins {
		if trimmed := strings.ToLower(strings.TrimSpace(o)); trimmed != "" {
			normalizedAllowed = append(normalizedAllowed, trimmed)
		}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if IsExcludedVersionRoute(r.URL.Path) || isWebDashboardClient(r, normalizedAllowed) {
				next.ServeHTTP(w, r)
				return
			}

			clientVer := strings.TrimSpace(r.Header.Get("X-App-Version"))
			if clientVer == "" || CompareSemver(clientVer, minVersion) < 0 {
				problem.Write(w, problem.Details{
					Type:   "https://api.nstsdc.org/errors/upgrade-required",
					Title:  "Upgrade Required",
					Status: http.StatusUpgradeRequired,
					Detail: "App version is no longer supported. Please update to at least " + minVersion + ".",
					Code:   "APP_VERSION_UNSUPPORTED",
				})
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func isWebDashboardClient(r *http.Request, allowedOrigins []string) bool {
	if strings.EqualFold(r.Header.Get("X-Client-Platform"), "web") {
		return true
	}
	if origin := strings.ToLower(r.Header.Get("Origin")); origin != "" {
		if matchesOrigin(origin, allowedOrigins) {
			return true
		}
	}
	if referer := strings.ToLower(r.Header.Get("Referer")); referer != "" {
		if matchesOrigin(referer, allowedOrigins) {
			return true
		}
	}
	if r.Header.Get("Sec-Fetch-Mode") != "" && r.Header.Get("X-App-Version") == "" {
		return true
	}
	return false
}

func matchesOrigin(candidate string, allowedOrigins []string) bool {
	if strings.HasPrefix(candidate, "http://localhost:") || strings.HasPrefix(candidate, "http://127.0.0.1:") {
		return true
	}
	for _, allowed := range allowedOrigins {
		if candidate == allowed || strings.HasPrefix(candidate, allowed) {
			return true
		}
	}
	return false
}
