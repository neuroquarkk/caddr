package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"caddr/internal/blob"
	"caddr/internal/config"
	"caddr/internal/db/postgres"
	"caddr/internal/interceptor"
	"caddr/internal/metric"
	"caddr/internal/service"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(),
		syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v\n", err)
	}

	b, err := blob.New(ctx, &cfg.Blob)
	if err != nil {
		log.Fatalf("blob connection failed: %v\n", err)
	}
	log.Println("blob connected successfully")

	p, err := postgres.New(ctx, cfg.POSTGRES_URL)
	if err != nil {
		log.Fatalf("database connection failed: %v\n", err)
	}
	defer p.Close()
	log.Println("database connected successfully")

	lis, err := net.Listen("tcp", ":8081")
	if err != nil {
		log.Fatalf("failed to listen: %v\n", err)
	}

	srv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.UnaryMetricInterceptor,
			interceptor.UnaryLoggingInterceptor,
		),
		grpc.ChainStreamInterceptor(
			interceptor.StreamingMetricInterceptor,
			interceptor.StreamLoggingInterceptor,
		),
	)

	service.Register(ctx, srv, cfg, b, p)
	reflection.Register(srv)
	go func() {
		log.Printf("starting service: %v\n", lis.Addr())
		if err := srv.Serve(lis); err != nil {
			log.Printf("failed to serve: %v\n", err)
			cancel()
		}
	}()

	mux := http.NewServeMux()
	metricHdl := metric.New()

	mux.Handle(
		"/metrics",
		promhttp.HandlerFor(metricHdl, promhttp.HandlerOpts{}),
	)

	httpSrv := &http.Server{
		Addr:    ":2626",
		Handler: mux,
	}
	go func() {
		log.Printf("starting internal HTTP server %s\n", httpSrv.Addr)
		if err := httpSrv.ListenAndServe(); err != nil {
			if !errors.Is(err, http.ErrServerClosed) {
				log.Printf(
					"failed to start internal HTTP server: %v\n",
					err,
				)
				cancel()
			}
		}
	}()

	<-ctx.Done()

	done := make(chan struct{})
	go func() {
		srv.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(10 * time.Second):
		srv.Stop()
	}
	httpSrv.Close()
}
