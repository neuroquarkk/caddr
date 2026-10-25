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

func (s *Service) UpdateRef(
	ctx context.Context,
	req *pb.UpdateRefRequest,
) (*pb.UpdateRefResponse, error) {
	if err := validateRefName(req.Name); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := validateKey(req.ObjectId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	err := s.db.UpdateRef(ctx, req.Name, req.ObjectId)
	if err != nil {
		if errors.Is(err, errs.ErrObjectNotFound) ||
			errors.Is(err, errs.ErrRefNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		log.Printf("failed to update ref: %v\n", err)
		return nil, status.Error(codes.Internal, "failed to update ref")
	}

	return &pb.UpdateRefResponse{}, nil
}

func (s *Service) GetRef(
	ctx context.Context,
	req *pb.GetRefRequest,
) (*pb.GetRefResponse, error) {
	if err := validateRefName(req.Name); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	r, err := s.db.GetRef(ctx, req.Name)
	if err != nil {
		if errors.Is(err, errs.ErrRefNotFound) {
			return nil, status.Error(codes.NotFound, "ref not found")
		}
		log.Printf("failed to get ref: %v\n", err)
		return nil, status.Error(codes.Internal, "failed to get ref")
	}

	return &pb.GetRefResponse{
		Name:     r.Name,
		ObjectId: r.Target,
	}, nil
}

func (s *Service) DeleteRef(
	ctx context.Context,
	req *pb.DeleteRefRequest,
) (*pb.DeleteRefResponse, error) {
	if err := validateRefName(req.Name); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := s.db.DeleteRef(ctx, req.Name); err != nil {
		log.Printf("failed to delete ref: %v\n", err)
		return nil, status.Error(codes.Internal, "failed to delete ref")
	}

	return &pb.DeleteRefResponse{}, nil
}

func (s *Service) ListRefs(
	ctx context.Context,
	req *pb.ListRefsRequest,
) (*pb.ListRefsResponse, error) {
	refs, err := s.db.ListRef(ctx)
	if err != nil {
		log.Printf("failed to list refs: %v\n", err)
		return nil, status.Error(codes.Internal, "failed to list refs")
	}

	out := make([]*pb.Ref, 0, len(refs))
	for _, r := range refs {
		out = append(out, &pb.Ref{
			Name:     r.Name,
			ObjectId: r.Target,
		})
	}

	return &pb.ListRefsResponse{
		Refs: out,
	}, nil
}
