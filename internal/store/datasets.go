package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/pennsieve/discover-publish-go/internal/model"
)

// GetDataset reads a single row from the `datasets` table. The schema selected
// here matches what the publish workflow needs: id, node_id, name,
// description, tags, license.
func (s *Store) GetDataset(ctx context.Context, datasetID int) (*model.Dataset, error) {
	const q = `
		SELECT id, node_id, name, description, tags, license
		FROM datasets
		WHERE id = @id
	`
	row := s.conn.QueryRow(ctx, q, pgx.NamedArgs{"id": datasetID})

	var (
		d           model.Dataset
		description *string
		license     *string
		tags        []string
	)
	if err := row.Scan(&d.ID, &d.NodeID, &d.Name, &description, &tags, &license); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrDatasetNotFound
		}
		return nil, fmt.Errorf("get dataset %d: %w", datasetID, err)
	}
	d.Description = description
	d.License = license
	d.Tags = tags
	return &d, nil
}

// GetIgnoreFiles returns the file basenames listed in `dataset_ignore_files`
// for the dataset.
func (s *Store) GetIgnoreFiles(ctx context.Context, datasetID int) ([]string, error) {
	const q = `
		SELECT file_name
		FROM dataset_ignore_files
		WHERE dataset_id = @id
	`
	rows, err := s.conn.Query(ctx, q, pgx.NamedArgs{"id": datasetID})
	if err != nil {
		return nil, fmt.Errorf("query dataset_ignore_files for %d: %w", datasetID, err)
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("scan dataset_ignore_files: %w", err)
		}
		out = append(out, name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate dataset_ignore_files: %w", err)
	}
	return out, nil
}
