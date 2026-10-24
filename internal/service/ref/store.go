package ref

import (
	"context"

	"caddr/internal/model"
)

type DBStore interface {
	CreateRef(ctx context.Context, name, objectId string) error
	UpdateRef(ctx context.Context, name, newObjectId string) error
	GetRef(ctx context.Context, name string) (*model.Ref, error)
	DeleteRef(ctx context.Context, name string) error
	ListRef(ctx context.Context) ([]model.Ref, error)
}
