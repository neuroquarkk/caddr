package postgres

import (
	"context"
	"errors"

	"caddr/internal/errs"
	"caddr/internal/model"

	"github.com/jackc/pgx/v5"
)

func (d *DB) CreateMetadata(
	ctx context.Context,
	m *model.Metadata,
) (bool, error) {
	query := `
		INSERT INTO metadata (id, hash, content_type, size_bytes)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (hash) DO NOTHING
	`
	tag, err := d.pool.Exec(
		ctx, query,
		m.Id, m.Hash, m.ContentType, m.SizeBytes,
	)
	if tag.RowsAffected() == 0 {
		return false, err
	}
	return true, err
}

func (d *DB) DeleteMetadata(
	ctx context.Context,
	id string,
) error {
	query := "DELETE FROM metadata WHERE id = $1"
	_, err := d.pool.Exec(ctx, query, id)
	return err
}

func (d *DB) GetMetadata(
	ctx context.Context,
	key string,
) (*model.Metadata, error) {
	query := `
		SELECT id, hash, content_type, size_bytes
		FROM metadata WHERE id = $1
	`
	var m model.Metadata

	err := d.pool.QueryRow(ctx, query, key).Scan(
		&m.Id, &m.Hash, &m.ContentType, &m.SizeBytes,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrObjectNotFound
		}
		return nil, err
	}

	return &m, nil
}

func (d *DB) ExistsMetadata(
	ctx context.Context,
	key string,
) (bool, error) {
	query := "SELECT EXISTS(SELECT 1 FROM metadata WHERE id = $1)"

	var exists bool
	err := d.pool.QueryRow(ctx, query, key).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}
