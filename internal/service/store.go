package service

import (
	"context"
	"io"
)

type BlobStore interface {
	Upload(context.Context, string, io.Reader) error
	Download(context.Context, string) (io.Reader, error)
	Delete(context.Context, string) error
	Exists(context.Context, string) (bool, error)
}
