package observability

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Metrics holds the isolated Prometheus registry and canonical API metrics.
type Metrics struct {
	Registry            *prometheus.Registry
	HTTPRequestsTotal   *prometheus.CounterVec
	HTTPRequestDuration *prometheus.HistogramVec
	RateLimitExceeded   *prometheus.CounterVec
	SSEActiveConns      *prometheus.GaugeVec
}

// NewMetrics constructs an isolated Prometheus registry with canonical nst_api_* metrics.
func NewMetrics() *Metrics {
	reg := prometheus.NewRegistry()
	reg.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	reqTotal := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "nst_api_http_requests_total",
			Help: "Total number of HTTP requests processed by API replicas",
		},
		[]string{"method", "route", "status_code", "status_class"},
	)

	reqDur := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "nst_api_http_request_duration_seconds",
			Help:    "HTTP request latency distribution in seconds",
			Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
		},
		[]string{"method", "route", "status_class"},
	)

	rateLimitTotal := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "nst_api_rate_limit_exceeded_total",
			Help: "Total number of requests rejected by rate limiters (429 Too Many Requests)",
		},
		[]string{"bucket"},
	)

	sseConns := prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "nst_api_sse_active_connections",
			Help: "Current active persistent Server-Sent Events (SSE) connections",
		},
		[]string{"stream_type"},
	)

	reg.MustRegister(reqTotal, reqDur, rateLimitTotal, sseConns)

	return &Metrics{
		Registry:            reg,
		HTTPRequestsTotal:   reqTotal,
		HTTPRequestDuration: reqDur,
		RateLimitExceeded:   rateLimitTotal,
		SSEActiveConns:      sseConns,
	}
}

// Handler returns the Prometheus HTTP scrape handler for this registry.
func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.Registry, promhttp.HandlerOpts{})
}

// ObserveRequest records HTTP request count and duration using normalized route templates.
func (m *Metrics) ObserveRequest(method, route string, statusCode int, d time.Duration) {
	if m == nil {
		return
	}
	statusStr := strconv.Itoa(statusCode)
	statusClass := strconv.Itoa(statusCode/100) + "xx"
	m.HTTPRequestsTotal.WithLabelValues(method, route, statusStr, statusClass).Inc()
	m.HTTPRequestDuration.WithLabelValues(method, route, statusClass).Observe(d.Seconds())
}

// NormalizeRoute returns the chi route template or "unmatched" for 404/unmatched routes.
func NormalizeRoute(r *http.Request, statusCode int) string {
	if rctx := chi.RouteContext(r.Context()); rctx != nil {
		if pat := rctx.RoutePattern(); pat != "" {
			return pat
		}
	}
	switch r.URL.Path {
	case "/health", "/ready", "/metrics":
		return r.URL.Path
	}
	if statusCode == http.StatusNotFound {
		return "unmatched"
	}
	return "unmatched"
}
