package interceptor

import (
	"caddr/internal/metric"
	"context"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

func UnaryMetricInterceptor(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	start := time.Now()
	resp, err := handler(ctx, req)
	duration := time.Since(start)

	st, _ := status.FromError(err)

	metric.ReqDurationSeconds.
		WithLabelValues(info.FullMethod).
		Observe(duration.Seconds())

	metric.ReqCount.
		WithLabelValues("unary", st.Code().String(), info.FullMethod).
		Inc()

	return resp, err
}

func StreamingMetricInterceptor(
	srv any,
	stream grpc.ServerStream,
	info *grpc.StreamServerInfo,
	handler grpc.StreamHandler,
) error {
	if skip(info.FullMethod) {
		return handler(srv, stream)
	}

	gauge := metric.ActiveStreams.WithLabelValues(info.FullMethod)
	gauge.Inc()
	defer gauge.Dec()

	err := handler(srv, stream)

	st, _ := status.FromError(err)
	metric.ReqCount.
		WithLabelValues(
			"stream", st.Code().String(), info.FullMethod,
		).
		Inc()

	return err
}

func skip(method string) bool {
	return strings.HasPrefix(method, "/grpc.reflection")
}
