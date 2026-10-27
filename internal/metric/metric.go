package metric

import "github.com/prometheus/client_golang/prometheus"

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
)

func New() *prometheus.Registry {
	reg := prometheus.NewRegistry()

	reg.MustRegister(
		ReqCount,
		ReqDurationSeconds,
		ActiveStreams,
		DedupHitsTotal,
		TransferBytesPerSec,
	)

	return reg
}
