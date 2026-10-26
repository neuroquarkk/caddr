package metric

import "github.com/prometheus/client_golang/prometheus"

var (
	ReqCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "caddr_grpc_request_count",
		}, []string{"type", "code", "method"})

	ReqDurationSeconds = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "caddr_grpc_request_duration_seconds",
			Buckets: prometheus.DefBuckets,
		}, []string{"method"})

	ActiveStreams = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "caddr_grpc_active_streams",
		}, []string{"method"})
)

func New() *prometheus.Registry {
	reg := prometheus.NewRegistry()

	reg.MustRegister(
		ReqCount,
		ReqDurationSeconds,
		ActiveStreams,
	)

	return reg
}
