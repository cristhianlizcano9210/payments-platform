package middleware

import (
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	RequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "payments_requests_total",
		Help: "Total number of transfer requests",
	}, []string{"vendor", "status"})

	RequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "payments_request_duration_seconds",
		Help:    "Latency of transfer requests",
		Buckets: prometheus.DefBuckets,
	}, []string{"vendor"})

	TxhashConfirmations = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "payments_txhash_confirmations_total",
		Help: "Total txhash validation results",
	}, []string{"result"})
)

// RecordRequest records metrics for a completed transfer request.
func RecordRequest(vendor string, success bool, duration time.Duration) {
	status := strconv.FormatBool(success)
	RequestsTotal.WithLabelValues(vendor, status).Inc()
	RequestDuration.WithLabelValues(vendor).Observe(duration.Seconds())
}

// RecordTxhash records the result of a txhash validation.
func RecordTxhash(result string) {
	TxhashConfirmations.WithLabelValues(result).Inc()
}
