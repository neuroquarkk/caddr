package metric

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	ReqCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "caddr_grpc_request_count",
			Help: "Total gRPC requests by type, status code and method",
		}, []string{"type", "code", "method"})

	ReqDurationSeconds = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "caddr_grpc_request_duration_seconds",
			Help:    "Duration of unary gRPC requests in seconds",
			Buckets: prometheus.DefBuckets,
		}, []string{"method"})

	ActiveStreams = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "caddr_grpc_active_streams",
			Help: "Currently active gRPC streams by method",
		}, []string{"method"})

	DedupHitsTotal = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "caddr_dedup_hits_total",
			Help: "Uploads and claims that reused existing content",
		},
	)

	TransferBytesPerSec = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "caddr_transfer_bytes_per_sec",
			Help:    "Transfer rate in bytes per second by direction",
			Buckets: prometheus.ExponentialBuckets(1<<20, 2, 12),
		}, []string{"direction"},
	)

	GCRuns = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "caddr_gc_runs_total",
			Help: "GC runs by outcome",
		}, []string{"outcome"})

	GCReclaimedBytes = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "caddr_gc_reclaimed_bytes",
			Help: "Total bytes reclaimed by GC",
		},
	)
)

func New() *prometheus.Registry {
	reg := prometheus.NewRegistry()

	reg.MustRegister(
		ReqCount,
		ReqDurationSeconds,
		ActiveStreams,
		DedupHitsTotal,
		TransferBytesPerSec,
		GCRuns,
		GCReclaimedBytes,
	)

	return reg
}

const minRateBytes = 64 << 10

func ObserveRate(direction string, n int64, d time.Duration) {
	if n < minRateBytes || d <= 0 {
		return
	}
	TransferBytesPerSec.
		WithLabelValues(direction).
		Observe(float64(n) / d.Seconds())
}
