package middleware

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

var trustedProxyPrefixes = []netip.Prefix{
	netip.MustParsePrefix("127.0.0.0/8"),
	netip.MustParsePrefix("::1/128"),
	netip.MustParsePrefix("169.254.0.0/16"),
	netip.MustParsePrefix("fe80::/10"),
	netip.MustParsePrefix("fc00::/7"),
	netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.168.0.0/16"),
}

// isTrustedProxy reports whether addr belongs to the internal K3s/Cloudflare proxy ranges
// configured in Express (`trust proxy` in apps/api/src/app.ts).
func isTrustedProxy(addr netip.Addr) bool {
	if !addr.IsValid() {
		return false
	}
	if addr.Is4In6() {
		addr = addr.Unmap()
	}
	for _, p := range trustedProxyPrefixes {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}

// ClientIP resolves the true client IP by stripping trusted proxy CIDRs right-to-left
// from X-Forwarded-For, preventing spoofed client X-Forwarded-For headers from forging
// rate-limit identity.
func ClientIP(r *http.Request) string {
	remoteIP := parseAddr(stripPort(r.RemoteAddr))
	if !remoteIP.IsValid() {
		return "127.0.0.1"
	}
	if remoteIP.Is4In6() {
		remoteIP = remoteIP.Unmap()
	}

	// Only inspect X-Forwarded-For if the immediate peer is a trusted proxy.
	if !isTrustedProxy(remoteIP) {
		return remoteIP.String()
	}

	xff := r.Header.Get("X-Forwarded-For")
	if strings.TrimSpace(xff) == "" {
		return remoteIP.String()
	}

	parts := strings.Split(xff, ",")
	for i := len(parts) - 1; i >= 0; i-- {
		candidate := parseAddr(strings.TrimSpace(parts[i]))
		if !candidate.IsValid() {
			// Malformed hop stops unwinding; fall back to last trusted/remote IP.
			return remoteIP.String()
		}
		if candidate.Is4In6() {
			candidate = candidate.Unmap()
		}
		if !isTrustedProxy(candidate) {
			return candidate.String()
		}
	}

	// Every hop in X-Forwarded-For was a trusted internal address; return the leftmost valid one.
	if first := parseAddr(strings.TrimSpace(parts[0])); first.IsValid() {
		if first.Is4In6() {
			first = first.Unmap()
		}
		return first.String()
	}
	return remoteIP.String()
}

func stripPort(hostPort string) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(hostPort))
	if err == nil {
		return host
	}
	return strings.TrimSpace(hostPort)
}

func parseAddr(raw string) netip.Addr {
	addr, err := netip.ParseAddr(strings.TrimSpace(raw))
	if err != nil {
		return netip.Addr{}
	}
	return addr
}
