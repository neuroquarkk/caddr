package service

import (
	"caddr/internal/config"
	"caddr/internal/service/object"
	"context"

	pb "caddr/gen/go"

	"google.golang.org/grpc"
)

type Store interface {
	object.DBStore
}

func Register(
	ctx context.Context,
	srv *grpc.Server,
	cfg *config.Config,
	b object.BlobStore,
	s Store,
) {
	obj := object.New(b, s)
	go obj.RunGC(ctx, cfg.GC_INTERVAL, cfg.GRACE)
	pb.RegisterObjectServiceServer(srv, obj)
}
