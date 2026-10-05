package interceptor

import (
	"context"
	"log"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

func UnaryLoggingInterceptor(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	start := time.Now()
	resp, err := handler(ctx, req)
	duration := time.Since(start)

	st, _ := status.FromError(err)
	log.Printf("method=%s | code=%s | duration=%s",
		info.FullMethod,
		st.Code(),
		duration,
	)

	return resp, err
}

func StreamLoggingInterceptor(
	srv any,
	stream grpc.ServerStream,
	info *grpc.StreamServerInfo,
	handler grpc.StreamHandler,
) error {
	err := handler(srv, stream)

	if !strings.HasPrefix(info.FullMethod, "/grpc.reflection") {
		st, _ := status.FromError(err)
		log.Printf("method=%s | code=%s",
			info.FullMethod,
			st.Code(),
		)
	}

	return err
}
