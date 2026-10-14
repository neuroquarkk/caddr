package service

import (
	"context"
	"io"

	"caddr/internal/model"
)

type BlobStore interface {
	Upload(context.Context, string, io.Reader) error
	Download(context.Context, string) (io.Reader, error)
	Delete(context.Context, string) error
	Exists(context.Context, string) (bool, error)
}

type DBStore interface {
	CreateMetadata(context.Context, string, string, string, int64) error
	DeleteMetadata(context.Context, string) error
	GetMetadata(context.Context, string) (*model.Metadata, error)
	ExistsMetadata(context.Context, string) (bool, error)
}
