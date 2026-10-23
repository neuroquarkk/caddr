package ref

import (
	"context"
	"errors"
	"log"

	pb "caddr/gen/go"
	"caddr/internal/errs"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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

func (s *Service) CreateRef(
	ctx context.Context,
	req *pb.CreateRefRequest,
) (*pb.CreateRefResponse, error) {
	if err := validateRefName(req.Name); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := validateKey(req.ObjectId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	err := s.db.CreateRef(ctx, req.Name, req.ObjectId)
	if err != nil {
		var (
			code    codes.Code
			message string
		)
		switch {
		case errors.Is(err, errs.ErrObjectNotFound):
			code = codes.NotFound
			message = err.Error()
		case errors.Is(err, errs.ErrRefAlreadyExists):
			code = codes.AlreadyExists
			message = err.Error()
		default:
			log.Printf("failed to create ref: %v\n", err)
			code = codes.Internal
			message = "failed to create ref"
		}
		return nil, status.Error(code, message)
	}

	return &pb.CreateRefResponse{}, nil
}
