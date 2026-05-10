package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/pennsieve/discover-publish-go/internal/model"
)

// ExportAllPackages walks every (non-deleted, non-restoring) package in a
// dataset and returns each one paired with the path of parent-package names
// leading up to it (excluding the package itself). Mirrors
// PackageManager.exportAll in pennsieve-api: a single recursive CTE.
func (s *Store) ExportAllPackages(ctx context.Context, datasetID int) ([]model.PackageWithPath, error) {
	const q = `
		WITH RECURSIVE export_packages AS (
			SELECT
				dataset_id,
				parent_id,
				ARRAY[]::VARCHAR[] AS path,
				id,
				node_id,
				name,
				type,
				state
			FROM packages
			WHERE dataset_id = @dataset_id
			  AND parent_id IS NULL
			  AND state NOT IN ('DELETING','DELETED','RESTORING')
			UNION
			SELECT
				children.dataset_id,
				children.parent_id,
				(parents.path || parents.name)::VARCHAR[] AS path,
				children.id,
				children.node_id,
				children.name,
				children.type,
				children.state
			FROM packages AS children
			INNER JOIN export_packages AS parents
			    ON children.parent_id = parents.id
			WHERE children.state NOT IN ('DELETING','DELETED','RESTORING')
		)
		SELECT id, node_id, name, path
		FROM export_packages
		WHERE state NOT IN ('DELETING','DELETED','RESTORING')
	`
	rows, err := s.conn.Query(ctx, q, pgx.NamedArgs{"dataset_id": datasetID})
	if err != nil {
		return nil, fmt.Errorf("query packages for dataset %d: %w", datasetID, err)
	}
	defer rows.Close()

	var out []model.PackageWithPath
	for rows.Next() {
		var (
			pkg  model.Package
			path []string
		)
		if err := rows.Scan(&pkg.ID, &pkg.NodeID, &pkg.Name, &path); err != nil {
			return nil, fmt.Errorf("scan packages row: %w", err)
		}
		out = append(out, model.PackageWithPath{Package: pkg, ParentPath: path})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate packages: %w", err)
	}
	return out, nil
}
