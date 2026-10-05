package main

import (
	"context"
	"log"
	"net"
	"os/signal"
	"syscall"

	pb "caddr/gen/go"
	"caddr/internal/interceptor"
	"caddr/internal/service"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(),
		syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	lis, err := net.Listen("tcp", ":8081")
	if err != nil {
		log.Fatalf("failed to listen: %v\n", err)
	}

	srv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(interceptor.UnaryLoggingInterceptor),
		grpc.ChainStreamInterceptor(interceptor.StreamLoggingInterceptor),
	)

	svc := service.New()
	pb.RegisterCaddrServiceServer(srv, svc)

	reflection.Register(srv)
	go func() {
		log.Printf("starting service: %v\n", lis.Addr())
		if err := srv.Serve(lis); err != nil {
			log.Printf("failed to serve: %v\n", err)
			cancel()
		}
	}()

	<-ctx.Done()
	srv.GracefulStop()
}
