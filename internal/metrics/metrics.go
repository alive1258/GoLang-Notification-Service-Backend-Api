package metrics

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	NotificationsCreated = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "notifications_created_total",
		Help: "Total notifications created",
	}, []string{"channel"})

	NotificationsSent = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "notifications_sent_total",
		Help: "Total notifications sent successfully",
	}, []string{"channel", "provider"})

	NotificationsFailed = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "notifications_failed_total",
		Help: "Total notifications that failed",
	}, []string{"channel", "provider"})

	NotificationsRetried = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "notifications_retried_total",
		Help: "Total retries scheduled",
	}, []string{"channel"})

	NotificationsDLQ = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "notifications_dlq_total",
		Help: "Total notifications sent to DLQ",
	}, []string{"channel"})

	ProviderLatency = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "provider_send_duration_seconds",
		Help:    "Provider send latency in seconds",
		Buckets: prometheus.DefBuckets,
	}, []string{"channel", "provider"})

	QueuePublishLatency = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "queue_publish_duration_seconds",
		Help:    "Queue publish latency",
		Buckets: prometheus.DefBuckets,
	})
)

func ObserveProviderSend(channel, provider string, start time.Time) {
	ProviderLatency.WithLabelValues(channel, provider).Observe(time.Since(start).Seconds())
}