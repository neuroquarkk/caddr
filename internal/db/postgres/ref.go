package postgres

import (
	"caddr/internal/errs"
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

func (d *DB) CreateRef(
	ctx context.Context,
	name, objectId string,
) error {
	_, err := d.pool.Exec(ctx, `
		INSERT INTO refs (name, target) VALUES ($1, $2)
	`, name, objectId)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return errs.ErrRefAlreadyExists
		case "23503":
			return errs.ErrObjectNotFound
		}
	}

	return err
}
