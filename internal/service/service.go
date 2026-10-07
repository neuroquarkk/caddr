package service

import (
	"context"
	"errors"
	"io"
	"log"
	"uuid"

	pb "caddr/gen/go"
	"caddr/internal/errs"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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

	pr, pw := io.Pipe()
	errCh := make(chan error, 1)

	go func() {
		err := s.blob.Upload(ctx, key, pr)
		pr.CloseWithError(err)
		errCh <- err
	}()

	var recvErr error
	for {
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

	data, err := s.blob.Download(stream.Context(), key)
	if err != nil {
		if errors.Is(err, errs.ErrObjectNotFound) {
			return status.Error(codes.NotFound, err.Error())
		}
		log.Printf("download error: %v\n", err)
		return status.Error(codes.Internal, "download failed")
	}

	buf := make([]byte, 1<<20)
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
