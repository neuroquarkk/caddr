package main

import (
	"context"
	"log"
	"net"
	"os/signal"
	"syscall"
	"time"

	"caddr/internal/blob"
	"caddr/internal/config"
	"caddr/internal/db/postgres"
	"caddr/internal/interceptor"
	"caddr/internal/service"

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
		grpc.ChainUnaryInterceptor(interceptor.UnaryLoggingInterceptor),
		grpc.ChainStreamInterceptor(interceptor.StreamLoggingInterceptor),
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
}
