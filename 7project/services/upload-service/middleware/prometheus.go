package middleware

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"service", "method", "path", "status"},
	)

	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request latencies in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"service", "method", "path"},
	)

	httpRequestsInFlight = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "http_requests_in_flight",
			Help: "Current number of HTTP requests being served",
		},
	)

	uploadQueueSize = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "upload_queue_size",
			Help: "Current number of uploads in the queue",
		},
	)

	transcodingJobsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "transcoding_jobs_total",
			Help: "Total number of transcoding jobs",
		},
		[]string{"status"},
	)

	videoStorageBytes = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "video_storage_bytes",
			Help: "Total video storage in bytes",
		},
		[]string{"quality"},
	)
)

// PrometheusMiddleware returns a Gin middleware that records Prometheus metrics
func PrometheusMiddleware(serviceName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip metrics endpoint to avoid recursion
		if c.Request.URL.Path == "/metrics" {
			c.Next()
			return
		}

		start := time.Now()
		httpRequestsInFlight.Inc()
		defer httpRequestsInFlight.Dec()

		// Process request
		c.Next()

		// Record metrics
		duration := time.Since(start).Seconds()
		status := strconv.Itoa(c.Writer.Status())
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}

		httpRequestsTotal.WithLabelValues(
			serviceName,
			c.Request.Method,
			path,
			status,
		).Inc()

		httpRequestDuration.WithLabelValues(
			serviceName,
			c.Request.Method,
			path,
		).Observe(duration)
	}
}

// RecordTranscodingJob records a transcoding job metric
func RecordTranscodingJob(status string) {
	transcodingJobsTotal.WithLabelValues(status).Inc()
}

// SetUploadQueueSize sets the upload queue size gauge
func SetUploadQueueSize(count float64) {
	uploadQueueSize.Set(count)
}

// RecordVideoStorage records video storage metrics
func RecordVideoStorage(quality string, bytes float64) {
	videoStorageBytes.WithLabelValues(quality).Set(bytes)
}
