package service

import (
	"context"
	"io"
	"time"

	"caddr/internal/model"
)

type BlobStore interface {
	Upload(ctx context.Context, key string, r io.Reader) error
	Download(ctx context.Context, hash string) (io.Reader, error)
	Delete(ctx context.Context, hash string) error
	Exists(ctx context.Context, key string) (bool, error)
	Promote(ctx context.Context, src, dst string) error
	Discard(ctx context.Context, id string) error
}

type DBStore interface {
	CreateMetadata(ctx context.Context, m *model.Metadata) (bool, error)
	DeleteMetadata(ctx context.Context, id string) error
	GetMetadata(ctx context.Context, id string) (*model.Metadata, error)
	ExistsMetadata(ctx context.Context, id string) (bool, error)

	ReapOne(
		ctx context.Context,
		grace time.Duration,
		remove func(ctx context.Context, hash string) error,
	) (bool, error)
}
