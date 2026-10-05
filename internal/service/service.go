package service

import (
	pb "caddr/gen/go"
	"context"
)

type Service struct {
	pb.UnimplementedCaddrServiceServer
}

func New() *Service {
	return &Service{}
}

func (s *Service) Ping(
	ctx context.Context,
	req *pb.PingRequest,
) (*pb.PingResponse, error) {
	return &pb.PingResponse{Message: "PONG"}, nil
}
