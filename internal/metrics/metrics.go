package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	RequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "ratelimit_requests_total",
			Help: "Total number of requests processed by the rate limiter",
		},
		[]string{"status"}, // "allowed" or "blocked"
	)

	RequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "ratelimit_request_duration_seconds",
			Help:    "Time taken to check rate limit",
			Buckets: prometheus.DefBuckets,
		},
		[]string{},
	)
)

// Init registers the metrics with Prometheus's default registry
func Init() {
	prometheus.MustRegister(RequestsTotal)
	prometheus.MustRegister(RequestDuration)
}
