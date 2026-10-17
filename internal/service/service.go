package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"uuid"

	pb "caddr/gen/go"
	"caddr/internal/errs"
	"caddr/internal/model"

	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type Service struct {
	pb.UnimplementedCaddrServiceServer
	blob          BlobStore
	db            DBStore
	maxUploadSize int64
}

func New(b BlobStore, d DBStore) *Service {
	return &Service{
		blob:          b,
		db:            d,
		maxUploadSize: 1 << 30, // 1 GiB
	}
}

func (s *Service) Ping(
	ctx context.Context,
	req *pb.PingRequest,
) (*pb.PingResponse, error) {
	return &pb.PingResponse{Message: "PONG"}, nil
}

func (s *Service) Upload(
	stream pb.CaddrService_UploadServer,
) error {
	ctx := stream.Context()
	key := uuid.New().String()

	rcv, err := stream.Recv()
	if err == io.EOF {
		return status.Error(codes.InvalidArgument, "empty upload")
	}
	if err != nil {
		return err
	}

	ct, err := resolveContentType(rcv.ContentType, rcv.Chunk)
	if err != nil {
		return status.Error(codes.InvalidArgument, err.Error())
	}

	pr, pw := io.Pipe()
	errCh := make(chan error, 1)

	go func() {
		err := s.blob.Upload(ctx, key, pr)
		pr.CloseWithError(err)
		errCh <- err
	}()

	var (
		recvErr error
		total   int64
	)

	h := sha256.New()
	for {
		total += int64(len(rcv.Chunk))
		if total > s.maxUploadSize {
			recvErr = status.Errorf(codes.ResourceExhausted,
				"upload exceeds %d bytes", s.maxUploadSize)
			break
		}

		h.Write(rcv.Chunk)
		if _, err := pw.Write(rcv.Chunk); err != nil {
			break
		}

		rcv, err = stream.Recv()
		if err == io.EOF {
			break
		}

		if err != nil {
			recvErr = err
			break
		}
	}
	pw.CloseWithError(recvErr)
	uploadErr := <-errCh

	if recvErr != nil {
		if _, ok := status.FromError(recvErr); ok {
			return recvErr
		}
		log.Printf("recv error: %v\n", recvErr)
		return status.Error(codes.Internal, "failed to receive upload")
	}

	if uploadErr != nil {
		log.Printf("upload error: %v\n", uploadErr)
		return status.Error(codes.Internal, "upload failed")
	}

	hash := hex.EncodeToString(h.Sum(nil))

	created, err := s.db.CreateMetadata(ctx, &model.Metadata{
		Id:          key,
		Hash:        hash,
		ContentType: ct,
		SizeBytes:   total,
	})
	if err != nil {
		log.Printf("create metadata error: %v\n", err)
		return status.Error(codes.Internal, "upload failed")
	}

	if created {
		if err := s.blob.Promote(ctx, key, hash); err != nil {
			log.Printf("failed to promote: %v\n", err)
			return status.Error(codes.Internal, "upload failed")
		}
	} else if err := s.blob.Discard(ctx, key); err != nil {
		log.Printf("discard tmp failed: %v\n", err)
	}

	return stream.SendAndClose(&pb.UploadResponse{
		Key: key,
	})
}

func (s *Service) Download(
	in *pb.DownloadRequest,
	stream pb.CaddrService_DownloadServer,
) error {
	key := in.Key
	if err := validateKey(key); err != nil {
		return status.Error(codes.InvalidArgument, err.Error())
	}

	ctx := stream.Context()

	md, err := s.db.GetMetadata(ctx, key)
	if err != nil {
		if errors.Is(err, errs.ErrObjectNotFound) {
			return status.Error(codes.NotFound, "object not found")
		}
		log.Printf("download database error: %v\n", err)
		return status.Error(codes.Internal, "download failed")
	}

	if err := stream.SetHeader(
		metadata.Pairs("x-content-type", md.ContentType),
	); err != nil {
		return err
	}

	data, err := s.blob.Download(ctx, md.Hash)
	if err != nil {
		if errors.Is(err, errs.ErrObjectNotFound) {
			return status.Error(codes.NotFound, err.Error())
		}
		log.Printf("download error: %v\n", err)
		return status.Error(codes.Internal, "download failed")
	}

	buf := make([]byte, 1<<20) // 1 MiB
	for {
		n, err := data.Read(buf)
		if n > 0 {
			if err := stream.Send(&pb.DownloadResponse{
				Chunk: buf[:n],
			}); err != nil {
				return err
			}
		}

		if err == io.EOF {
			return nil
		}
		if err != nil {
			log.Printf("download failed: %v\n", err)
			return status.Error(codes.Internal, "download failed")
		}
	}
}

func (s *Service) Delete(
	ctx context.Context,
	req *pb.DeleteRequest,
) (*pb.DeleteResponse, error) {
	key := req.Key
	if err := validateKey(key); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	var g errgroup.Group

	g.Go(func() error {
		if err := s.blob.Delete(ctx, key); err != nil {
			log.Printf("delete failed: %v\n", err)
			return err
		}
		return nil
	})

	g.Go(func() error {
		if err := s.db.DeleteMetadata(ctx, key); err != nil {
			log.Printf("failed to delete metadata: %v\n", err)
			return err
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, status.Error(codes.Internal, "delete failed")
	}

	return &pb.DeleteResponse{}, nil
}

func (s *Service) Exists(
	ctx context.Context,
	req *pb.ExistsRequest,
) (*pb.ExistsResponse, error) {
	key := req.Key
	if err := validateKey(key); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	exists, err := s.db.ExistsMetadata(ctx, key)
	if err != nil {
		log.Printf("exists failed: %v\n", err)
		return nil, status.Error(codes.Internal, "exists failed")
	}

	return &pb.ExistsResponse{
		Exists: exists,
	}, nil
}

func (s *Service) GetMetadata(
	ctx context.Context,
	req *pb.GetMetadataRequest,
) (*pb.GetMetadataResponse, error) {
	key := req.Key
	if err := validateKey(key); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	data, err := s.db.GetMetadata(ctx, key)
	if err != nil {
		if errors.Is(err, errs.ErrObjectNotFound) {
			return nil, status.Error(codes.NotFound, "metadata not found")
		}
		log.Printf("metadata get failed: %v\n", err)
		return nil, status.Error(codes.Internal, "metadata get failed")
	}

	return &pb.GetMetadataResponse{
		Key:         data.Id,
		SizeBytes:   data.SizeBytes,
		Hash:        data.Hash,
		ContentType: data.ContentType,
	}, nil
}
