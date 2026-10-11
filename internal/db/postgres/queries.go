package postgres

import "context"

func (d *DB) CreateMetadata(
	ctx context.Context,
	id string,
	size int64,
) error {
	query := "INSERT INTO metadata (id, size_bytes) VALUES ($1, $2)"
	_, err := d.pool.Exec(ctx, query, id, size)
	return err
}
