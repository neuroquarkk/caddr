package ref

import (
	"context"

	pb "caddr/gen/go"
)

type Service struct {
	pb.UnimplementedRefServiceServer
	db DBStore
}

func New(d DBStore) *Service {
	return &Service{db: d}
}

func (s *Service) Ping(
	ctx context.Context,
	req *pb.PingRequest,
) (*pb.PingResponse, error) {
	return &pb.PingResponse{Message: "PONG"}, nil
}
