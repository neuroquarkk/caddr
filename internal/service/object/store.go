package object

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
	Promote(ctx context.Context, src, dst string) error
	Discard(ctx context.Context, id string) error
}

type DBStore interface {
	DeleteMetadata(ctx context.Context, id string) error
	GetMetadata(ctx context.Context, id string) (*model.Metadata, error)
	ExistsMetadata(ctx context.Context, id string) (bool, error)

	CreateMetadata(
		ctx context.Context,
		m *model.Metadata,
		promote func(ctx context.Context) error,
	) (bool, error)

	ReapOne(
		ctx context.Context,
		grace time.Duration,
		remove func(ctx context.Context, hash string) error,
	) (int64, bool, error)

	ClaimMetadata(ctx context.Context, m *model.Metadata) error
}
