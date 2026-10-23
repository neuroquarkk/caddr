package ref

import "context"

type DBStore interface{
	CreateRef(ctx context.Context, name, objectId string) error
}
