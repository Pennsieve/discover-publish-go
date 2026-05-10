package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/pennsieve/discover-publish-go/internal/model"
)

// GetBanner returns the dataset's banner asset, or ErrDatasetBannerMissing if
// `datasets.banner_id` is NULL.
func (s *Store) GetBanner(ctx context.Context, datasetID int) (*model.DatasetAsset, error) {
	a, err := s.getDatasetAssetVia(ctx, datasetID, "banner_id")
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrDatasetBannerMissing
	}
	return a, err
}

// GetReadme returns the dataset's readme asset, or ErrDatasetReadmeMissing if
// `datasets.readme_id` is NULL.
func (s *Store) GetReadme(ctx context.Context, datasetID int) (*model.DatasetAsset, error) {
	a, err := s.getDatasetAssetVia(ctx, datasetID, "readme_id")
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrDatasetReadmeMissing
	}
	return a, err
}

func (s *Store) getDatasetAssetVia(ctx context.Context, datasetID int, fkColumn string) (*model.DatasetAsset, error) {
	// fkColumn is hard-coded by callers within this file, never user input.
	q := fmt.Sprintf(`
		SELECT a.id, a.name, a.s3_bucket, a.s3_key
		FROM datasets d
		JOIN dataset_assets a ON d.%s = a.id
		WHERE d.id = @id
	`, fkColumn)

	row := s.conn.QueryRow(ctx, q, pgx.NamedArgs{"id": datasetID})

	var a model.DatasetAsset
	if err := row.Scan(&a.ID, &a.Name, &a.S3Bucket, &a.S3Key); err != nil {
		return nil, err
	}
	return &a, nil
}

// TxRunner is the subset of *pgx.Conn that GetOrCreateChangelog uses to run
// the get-or-create within a transaction.
type TxRunner interface {
	BeginTx(ctx context.Context, opts pgx.TxOptions) (pgx.Tx, error)
}

// GetOrCreateChangelog returns the dataset's changelog asset, creating one if
// `datasets.changelog_id` is NULL. When creating, the caller's uploadDefault
// callback is invoked to upload the default changelog text to S3 — if that
// fails, the DB transaction is rolled back. Mirrors
// DatasetAssetsManager.getOrCreateChangelog.
func (s *Store) GetOrCreateChangelog(
	ctx context.Context,
	conn TxRunner,
	organizationID, datasetID int,
	bucket, filename string,
	uploadDefault func(asset model.DatasetAsset) error,
) (*model.DatasetAsset, error) {
	tx, err := conn.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("begin changelog tx: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()

	const lookupQ = `
		SELECT a.id, a.name, a.s3_bucket, a.s3_key
		FROM datasets d
		JOIN dataset_assets a ON d.changelog_id = a.id
		WHERE d.id = @id
	`
	row := tx.QueryRow(ctx, lookupQ, pgx.NamedArgs{"id": datasetID})
	var existing model.DatasetAsset
	switch err := row.Scan(&existing.ID, &existing.Name, &existing.S3Bucket, &existing.S3Key); {
	case err == nil:
		if err := tx.Commit(ctx); err != nil {
			return nil, fmt.Errorf("commit changelog tx: %w", err)
		}
		committed = true
		return &existing, nil
	case errors.Is(err, pgx.ErrNoRows):
		// fall through to create
	default:
		return nil, fmt.Errorf("lookup changelog: %w", err)
	}

	assetUUID := uuid.New()
	s3Key := fmt.Sprintf("%d/%d/%s/%s", organizationID, datasetID, assetUUID.String(), filename)

	const insertQ = `
		INSERT INTO dataset_assets (id, name, s3_bucket, s3_key, dataset_id)
		VALUES (@id, @name, @s3_bucket, @s3_key, @dataset_id)
	`
	if _, err := tx.Exec(ctx, insertQ, pgx.NamedArgs{
		"id":         assetUUID,
		"name":       filename,
		"s3_bucket":  bucket,
		"s3_key":     s3Key,
		"dataset_id": datasetID,
	}); err != nil {
		return nil, fmt.Errorf("insert dataset_assets: %w", err)
	}

	const linkQ = `UPDATE datasets SET changelog_id = @asset_id WHERE id = @dataset_id`
	if _, err := tx.Exec(ctx, linkQ, pgx.NamedArgs{"asset_id": assetUUID, "dataset_id": datasetID}); err != nil {
		return nil, fmt.Errorf("update datasets.changelog_id: %w", err)
	}

	asset := model.DatasetAsset{
		ID:       assetUUID.String(),
		Name:     filename,
		S3Bucket: bucket,
		S3Key:    s3Key,
	}
	if uploadDefault != nil {
		if err := uploadDefault(asset); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit changelog tx: %w", err)
	}
	committed = true
	return &asset, nil
}
