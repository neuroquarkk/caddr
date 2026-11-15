package postgres

import (
	"context"
	"errors"
	"time"

	"caddr/internal/errs"
	"caddr/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (d *DB) CreateMetadata(
	ctx context.Context,
	m *model.Metadata,
	promote func(ctx context.Context) error,
) (bool, error) {
	// 1. upsert the blob row: insert with ref_count 1 or increment existing
	// 2. insert the metadata row
	// 3. if it was the first reference (ref_count == 1), run promote
	// 4. commit
	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	var count int
	err = tx.QueryRow(ctx, `
		INSERT INTO blobs (hash, size_bytes, ref_count)
		VALUES ($1, $2, 1)
		ON CONFLICT (hash) DO UPDATE
			SET ref_count = blobs.ref_count + 1, unref_at = NULL
		RETURNING ref_count
	`, m.Hash, m.SizeBytes).Scan(&count)
	if err != nil {
		return false, err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO metadata (id, hash, content_type)
		VALUES ($1, $2, $3)
	`, m.Id, m.Hash, m.ContentType); err != nil {
		return false, err
	}

	// gc can delete the stored object but can fail to commit transaction,
	// leaving a row with ref_count = 0 and no object
	// promoting here puts the object back
	if count == 1 {
		if err := promote(ctx); err != nil {
			return false, err
		}
	}

	return count > 1, tx.Commit(ctx)
}

func (d *DB) DeleteMetadata(
	ctx context.Context,
	id string,
) error {
	// 1. delete the metadata row and read its hash. a fk violation means a ref
	//    still points at it (ErrInUse)
	// 2. decrement the blob's ref_count and unref_at when it reaches 0
	// 3. commit
	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var hash string
	err = tx.QueryRow(ctx,
		`DELETE FROM metadata WHERE id = $1 RETURNING hash`, id,
	).Scan(&hash)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return errs.ErrInUse
		}

		if errors.Is(err, pgx.ErrNoRows) {
			return errs.ErrObjectNotFound
		}
		return err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE blobs
		SET
			ref_count = ref_count - 1,
			unref_at = CASE
				WHEN ref_count - 1 = 0 THEN NOW()
				ELSE unref_at
			END
		WHERE hash = $1
	`, hash); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (d *DB) GetMetadata(
	ctx context.Context,
	key string,
) (*model.Metadata, error) {
	query := `
		SELECT m.id, m.hash, m.content_type, b.size_bytes
		FROM metadata m
		JOIN blobs b ON b.hash = m.hash
		WHERE m.id = $1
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

func (d *DB) ReapOne(
	ctx context.Context,
	grace time.Duration,
	remove func(ctx context.Context, hash string) error,
) (int64, bool, error) {
	// 1. lock one blob with ref_count 0 and unref_at older than grace
	//    SKIP LOCKED lets several instaces run without blocking each other
	// 2. delete the blob row
	// 3. delete the stored object
	// 4. commit
	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return 0, false, err
	}
	defer tx.Rollback(ctx)

	var (
		hash string
		size int64
	)
	err = tx.QueryRow(ctx, `
		SELECT hash, size_bytes FROM blobs
		WHERE ref_count = 0
			AND unref_at < NOW() - make_interval(secs => $1)
		LIMIT 1
		FOR UPDATE SKIP LOCKED
	`, grace.Seconds()).Scan(&hash, &size)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, false, nil
		}
		return 0, false, err
	}

	if _, err := tx.Exec(ctx,
		`DELETE FROM blobs WHERE hash = $1`, hash,
	); err != nil {
		return 0, false, err
	}

	if err := remove(ctx, hash); err != nil {
		return 0, false, err
	}

	return size, true, tx.Commit(ctx)
}

func (d *DB) ClaimMetadata(
	ctx context.Context,
	m *model.Metadata,
) error {
	// 1. increment ref_count but only where it is above 0
	// 2. insert metadata row
	// 3. commit
	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
		UPDATE blobs SET ref_count = ref_count + 1
		WHERE hash = $1 AND ref_count > 0
	`, m.Hash)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrObjectNotFound
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO metadata (id, hash, content_type)
		VALUES ($1, $2, $3)
		`, m.Id, m.Hash, m.ContentType); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
