package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

func (d *DB) ReapOne(
	ctx context.Context,
	grace time.Duration,
	remove func(ctx context.Context, hash string) error,
) (bool, error) {
	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	var hash string
	err = tx.QueryRow(ctx, `
		SELECT hash FROM blobs
		WHERE ref_count = 0
			AND unref_at < NOW() - make_interval(secs => $1)
		LIMIT 1
		FOR UPDATE SKIP LOCKED
	`, grace.Seconds()).Scan(&hash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	if _, err := tx.Exec(ctx,
		`DELETE FROM blobs WHERE hash = $1`, hash,
	); err != nil {
		return false, err
	}

	if err := remove(ctx, hash); err != nil {
		return false, err
	}

	return true, tx.Commit(ctx)
}
