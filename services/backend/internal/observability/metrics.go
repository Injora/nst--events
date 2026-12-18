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
	Registry              *prometheus.Registry
	HTTPRequestsTotal     *prometheus.CounterVec
	HTTPRequestDuration   *prometheus.HistogramVec
	RateLimitExceeded     *prometheus.CounterVec
	SSEActiveConns        *prometheus.GaugeVec
	SSEConnectionsTotal   *prometheus.CounterVec
	SSEEventsPublished    *prometheus.CounterVec
	SSEEventsDelivered    *prometheus.CounterVec
	SSEListenerReconnects prometheus.Counter
	SSENotificationErrors *prometheus.CounterVec
	SSESubscriberOverflow *prometheus.CounterVec
	SSEWriteErrors        *prometheus.CounterVec
	SSEResyncTotal        *prometheus.CounterVec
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

	sseConnsTotal := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "nst_api_sse_connections_total",
			Help: "Total SSE connection lifecycle transitions by stream_type and outcome",
		},
		[]string{"stream_type", "outcome"},
	)

	ssePublished := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "nst_api_sse_events_published_total",
			Help: "Total SSE events published to local channel subscribers",
		},
		[]string{"stream_type"},
	)

	sseDelivered := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "nst_api_sse_events_delivered_total",
			Help: "Total SSE events flushed to connected clients",
		},
		[]string{"stream_type"},
	)

	sseReconnects := prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "nst_api_sse_listener_reconnects_total",
			Help: "Total PostgreSQL LISTEN/NOTIFY connection reconnect attempts",
		},
	)

	sseNotifErrors := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "nst_api_sse_notification_errors_total",
			Help: "Total PostgreSQL notification listener errors by reason",
		},
		[]string{"reason"},
	)

	sseOverflow := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "nst_api_sse_subscriber_overflow_total",
			Help: "Total slow SSE subscribers evicted due to bounded buffer overflow",
		},
		[]string{"stream_type"},
	)

	sseWriteErrs := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "nst_api_sse_write_errors_total",
			Help: "Total SSE response stream write/flush errors",
		},
		[]string{"stream_type"},
	)

	sseResync := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "nst_api_sse_resync_total",
			Help: "Total SSE Last-Event-ID replay/resync attempts by stream_type and outcome",
		},
		[]string{"stream_type", "outcome"},
	)

	reg.MustRegister(
		reqTotal,
		reqDur,
		rateLimitTotal,
		sseConns,
		sseConnsTotal,
		ssePublished,
		sseDelivered,
		sseReconnects,
		sseNotifErrors,
		sseOverflow,
		sseWriteErrs,
		sseResync,
	)

	return &Metrics{
		Registry:              reg,
		HTTPRequestsTotal:     reqTotal,
		HTTPRequestDuration:   reqDur,
		RateLimitExceeded:     rateLimitTotal,
		SSEActiveConns:        sseConns,
		SSEConnectionsTotal:   sseConnsTotal,
		SSEEventsPublished:    ssePublished,
		SSEEventsDelivered:    sseDelivered,
		SSEListenerReconnects: sseReconnects,
		SSENotificationErrors: sseNotifErrors,
		SSESubscriberOverflow: sseOverflow,
		SSEWriteErrors:        sseWriteErrs,
		SSEResyncTotal:        sseResync,
	}
}

// PoolStatSnapshot captures low-cardinality pgxpool metrics for Prometheus export.
type PoolStatSnapshot struct {
	TotalConns           int32
	AcquiredConns        int32
	IdleConns            int32
	MaxConns             int32
	AcquireCount         int64
	AcquireDurationSec   float64
	EmptyAcquireCount    int64
	CanceledAcquireCount int64
}

type poolCollector struct {
	statFn            func() PoolStatSnapshot
	totalConns        *prometheus.Desc
	acquiredConns     *prometheus.Desc
	idleConns         *prometheus.Desc
	maxConns          *prometheus.Desc
	acquireCount      *prometheus.Desc
	acquireDuration   *prometheus.Desc
	emptyAcquireCount *prometheus.Desc
	canceledCount     *prometheus.Desc
}

func (c *poolCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.totalConns
	ch <- c.acquiredConns
	ch <- c.idleConns
	ch <- c.maxConns
	ch <- c.acquireCount
	ch <- c.acquireDuration
	ch <- c.emptyAcquireCount
	ch <- c.canceledCount
}

func (c *poolCollector) Collect(ch chan<- prometheus.Metric) {
	s := c.statFn()
	ch <- prometheus.MustNewConstMetric(c.totalConns, prometheus.GaugeValue, float64(s.TotalConns))
	ch <- prometheus.MustNewConstMetric(c.acquiredConns, prometheus.GaugeValue, float64(s.AcquiredConns))
	ch <- prometheus.MustNewConstMetric(c.idleConns, prometheus.GaugeValue, float64(s.IdleConns))
	ch <- prometheus.MustNewConstMetric(c.maxConns, prometheus.GaugeValue, float64(s.MaxConns))
	ch <- prometheus.MustNewConstMetric(c.acquireCount, prometheus.CounterValue, float64(s.AcquireCount))
	ch <- prometheus.MustNewConstMetric(c.acquireDuration, prometheus.CounterValue, s.AcquireDurationSec)
	ch <- prometheus.MustNewConstMetric(c.emptyAcquireCount, prometheus.CounterValue, float64(s.EmptyAcquireCount))
	ch <- prometheus.MustNewConstMetric(c.canceledCount, prometheus.CounterValue, float64(s.CanceledAcquireCount))
}

// RegisterPoolStats registers a zero-cardinality Prometheus collector for pgxpool statistics.
func (m *Metrics) RegisterPoolStats(statFn func() PoolStatSnapshot) {
	if m == nil || m.Registry == nil || statFn == nil {
		return
	}
	_ = m.Registry.Register(&poolCollector{
		statFn:            statFn,
		totalConns:        prometheus.NewDesc("nst_db_pool_total_conns", "Total connections in pgxpool", nil, nil),
		acquiredConns:     prometheus.NewDesc("nst_db_pool_acquired_conns", "Currently acquired connections in pgxpool", nil, nil),
		idleConns:         prometheus.NewDesc("nst_db_pool_idle_conns", "Currently idle connections in pgxpool", nil, nil),
		maxConns:          prometheus.NewDesc("nst_db_pool_max_conns", "Configured maximum connections in pgxpool", nil, nil),
		acquireCount:      prometheus.NewDesc("nst_db_pool_acquire_total", "Cumulative pgxpool connection acquisitions", nil, nil),
		acquireDuration:   prometheus.NewDesc("nst_db_pool_acquire_duration_seconds_total", "Cumulative pgxpool acquire wait duration in seconds", nil, nil),
		emptyAcquireCount: prometheus.NewDesc("nst_db_pool_empty_acquire_total", "Cumulative acquisitions that waited because pool was empty", nil, nil),
		canceledCount:     prometheus.NewDesc("nst_db_pool_canceled_acquire_total", "Cumulative acquisitions canceled due to context timeout/cancellation", nil, nil),
	})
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
