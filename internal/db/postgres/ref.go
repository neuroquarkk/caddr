package postgres

import (
	"caddr/internal/errs"
	"caddr/internal/model"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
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

func (d *DB) UpdateRef(
	ctx context.Context,
	name, newObjectId string,
) error {
	tag, err := d.pool.Exec(ctx, `
		UPDATE refs SET target = $2 WHERE name = $1
	`, name, newObjectId)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return errs.ErrObjectNotFound
		}
		return err
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrRefNotFound
	}

	return nil
}

func (d *DB) GetRef(
	ctx context.Context,
	name string,
) (*model.Ref, error) {
	var m model.Ref

	err := d.pool.QueryRow(ctx, `
		SELECT name, target FROM refs WHERE name = $1
	`, name).Scan(&m.Name, &m.Target)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrRefNotFound
		}
		return nil, err
	}

	return &m, nil
}

func (d *DB) DeleteRef(ctx context.Context, name string) error {
	_, err := d.pool.Exec(ctx, `
		DELETE FROM refs WHERE name = $1
	`, name)
	return err
}
