// Package worker implements the Phase G Go background worker for notification_jobs and maintenance sweeps.
package worker

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

// Metrics holds the isolated Prometheus registry and canonical nst_* worker metrics.
type Metrics struct {
	Registry           *prometheus.Registry
	JobsProcessedTotal *prometheus.CounterVec
	QueueDepth         *prometheus.GaugeVec
	ProcessingDuration *prometheus.HistogramVec
	ExpoAPIErrorsTotal *prometheus.CounterVec
}

// NewMetrics constructs an isolated Prometheus registry preserving the Node worker metric names and labels.
func NewMetrics() *Metrics {
	reg := prometheus.NewRegistry()
	reg.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	jobsProcessed := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "nst_jobs_processed_total",
			Help: "Total number of notification jobs that reached a terminal or successful state",
		},
		[]string{"status", "notification_type"},
	)

	queueDepth := prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "nst_queue_depth",
			Help: "The current number of jobs sitting in the queue, grouped by their lifecycle status",
		},
		[]string{"status"},
	)

	procDuration := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "nst_processing_duration_seconds",
			Help:    "Processing latency from the moment a job is claimed to the moment its execution block completes",
			Buckets: []float64{0.1, 0.5, 1, 2, 5, 15, 30},
		},
		[]string{"job_type"},
	)

	expoErrors := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "nst_expo_api_errors_total",
			Help: "Total number of Expo API errors encountered during push sending or receipt polling",
		},
		[]string{"error_code"},
	)

	reg.MustRegister(jobsProcessed, queueDepth, procDuration, expoErrors)
	return &Metrics{
		Registry:           reg,
		JobsProcessedTotal: jobsProcessed,
		QueueDepth:         queueDepth,
		ProcessingDuration: procDuration,
		ExpoAPIErrorsTotal: expoErrors,
	}
}
