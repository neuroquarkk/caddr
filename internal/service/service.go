package service

import (
	"caddr/internal/config"
	"caddr/internal/service/object"
	"caddr/internal/service/ref"
	"context"

	pb "caddr/gen/go"

	"google.golang.org/grpc"
)

type Store interface {
	object.DBStore
	ref.DBStore
}

func Register(
	ctx context.Context,
	srv *grpc.Server,
	cfg *config.Config,
	b object.BlobStore,
	s Store,
) {
	obj := object.New(b, s)
	go obj.RunGC(ctx, cfg.GC_INTERVAL, cfg.GC_GRACE)
	pb.RegisterObjectServiceServer(srv, obj)

	r := ref.New(s)
	pb.RegisterRefServiceServer(srv, r)
}
