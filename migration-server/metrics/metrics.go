package metrics

import (
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	ServiceInfo = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "migration_service_info",
		Help: "Static service identity label (service name and run mode).",
	}, []string{"service", "mode"})

	DiffRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "migration_diff_requests_total",
		Help: "Total number of diff executions by migration_key.",
	}, []string{"migration_key"})

	DiffHasDiffTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "migration_diff_has_diff_total",
		Help: "Total number of diff executions that found differences.",
	}, []string{"migration_key"})

	DiffDurationSeconds = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "migration_diff_duration_seconds",
		Help:    "Diff execution duration in seconds.",
		Buckets: prometheus.DefBuckets,
	}, []string{"migration_key"})

	AlertSentTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "migration_alert_sent_total",
		Help: "Total number of alerts dispatched.",
	}, []string{"migration_key", "channel"})

	AlertSuppressedTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "migration_alert_suppressed_total",
		Help: "Total number of alerts suppressed by rate limiting.",
	}, []string{"migration_key"})

	AlertDroppedTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "migration_alert_dropped_total",
		Help: "Total number of alerts dropped because the alert queue was full.",
	}, []string{"migration_key"})
)

// Handler exposes the Prometheus /metrics endpoint for Gin.
func Handler() gin.HandlerFunc {
	h := promhttp.Handler()
	return func(c *gin.Context) {
		h.ServeHTTP(c.Writer, c.Request)
	}
}
