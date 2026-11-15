package object

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"time"
	"uuid"

	pb "caddr/gen/go"
	"caddr/internal/errs"
	"caddr/internal/metric"
	"caddr/internal/model"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const defaultCt = "application/octet-stream"

type Service struct {
	pb.UnimplementedObjectServiceServer
	blob          BlobStore
	db            DBStore
	maxUploadSize int64
	wait          time.Duration
	upload        limiter
	download      limiter
}

type Limits struct {
	MaxUploads   int
	MaxDownloads int
	Wait         time.Duration
}

func New(b BlobStore, d DBStore, lim Limits) *Service {
	return &Service{
		blob:          b,
		db:            d,
		maxUploadSize: 1 << 30, // 1 GiB
		wait:          lim.Wait,
		upload:        newLimiter(lim.MaxUploads),
		download:      newLimiter(lim.MaxDownloads),
	}
}

func (s *Service) Ping(
	ctx context.Context,
	req *pb.PingRequest,
) (*pb.PingResponse, error) {
	return &pb.PingResponse{Message: "PONG"}, nil
}

func (s *Service) Upload(
	stream pb.ObjectService_UploadServer,
) error {
	ctx := stream.Context()

	if !s.upload.acquire(ctx, s.wait) {
		return status.Error(codes.ResourceExhausted,
			"too many concurrent upload")
	}
	defer s.upload.release()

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

	defer func() {
		// detached from stream so cleanup still runs after client cancel
		dCtx, cancel := context.WithTimeout(
			context.WithoutCancel(ctx),
			10*time.Second,
		)
		defer cancel()
		if err := s.blob.Discard(dCtx, key); err != nil {
			log.Printf("discard tmp failed: %v\n", err)
		}
	}()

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
	start := time.Now()
	for {
		total += int64(len(rcv.Chunk))
		if total > s.maxUploadSize {
			recvErr = status.Errorf(codes.InvalidArgument,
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
	elapsed := time.Since(start)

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

	metric.ObserveRate("upload", total, elapsed)

	hash := hex.EncodeToString(h.Sum(nil))
	md := &model.Metadata{
		Id:          key,
		Hash:        hash,
		ContentType: ct,
		SizeBytes:   total,
	}

	promote := func(ctx context.Context) error {
		if err := s.blob.Promote(ctx, key, hash); err != nil {
			return fmt.Errorf("promote: %w", err)
		}
		return nil
	}

	deduped, err := s.db.CreateMetadata(ctx, md, promote)
	if err != nil {
		log.Printf("create metadata error: %v\n", err)
		return status.Error(codes.Internal, "upload failed")
	}

	if deduped {
		metric.DedupHitsTotal.Inc()
	}

	return stream.SendAndClose(&pb.UploadResponse{
		Key: key,
	})
}

func (s *Service) Download(
	in *pb.DownloadRequest,
	stream pb.ObjectService_DownloadServer,
) error {
	ctx := stream.Context()

	if !s.download.acquire(ctx, s.wait) {
		return status.Error(codes.ResourceExhausted,
			"too many concurrent download")
	}
	defer s.download.release()

	key := in.Key
	if err := validateKey(key); err != nil {
		return status.Error(codes.InvalidArgument, err.Error())
	}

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
	start := time.Now()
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
			metric.ObserveRate("download", md.SizeBytes, time.Since(start))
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

	if err := s.db.DeleteMetadata(ctx, key); err != nil {
		var (
			code    codes.Code
			message string
		)
		switch {
		case errors.Is(err, errs.ErrObjectNotFound):
			code = codes.NotFound
			message = err.Error()
		case errors.Is(err, errs.ErrInUse):
			code = codes.FailedPrecondition
			message = err.Error()
		default:
			log.Printf("delete metadata failed: %v\n", err)
			code = codes.Internal
			message = "delete metadata failed"
		}
		return nil, status.Error(code, message)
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

func (s *Service) Claim(
	ctx context.Context,
	req *pb.ClaimRequest,
) (*pb.ClaimResponse, error) {
	if err := validateHash(req.Hash); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	ct := defaultCt
	if req.ContentType != "" {
		var err error
		if ct, err = normalizeContentType(req.ContentType); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
	}

	key := uuid.New().String()
	err := s.db.ClaimMetadata(ctx, &model.Metadata{
		Id:          key,
		ContentType: ct,
		Hash:        req.Hash,
	})
	if err != nil {
		if errors.Is(err, errs.ErrObjectNotFound) {
			return nil, status.Error(codes.NotFound, "content not found")
		}
		log.Printf("claim failed: %v\n", err)
		return nil, status.Error(codes.Internal, "claim failed")
	}

	metric.DedupHitsTotal.Inc()
	return &pb.ClaimResponse{Key: key}, nil
}
