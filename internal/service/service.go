package service

import (
	"context"

	pb "caddr/gen/go"
)

type Service struct {
	pb.UnimplementedCaddrServiceServer
	blob BlobStore
}

func New(b BlobStore) *Service {
	return &Service{
		blob: b,
	}
}

func (s *Service) Ping(
	ctx context.Context,
	req *pb.PingRequest,
) (*pb.PingResponse, error) {
	return &pb.PingResponse{Message: "PONG"}, nil
}
