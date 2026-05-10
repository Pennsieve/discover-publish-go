package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/pennsieve/discover-publish-go/internal/model"
)

// GetSourceFiles returns the source files (files where object_type='Source')
// attached to the given package, excluding any whose upload is still pending.
// Mirrors FileManager.getSources(pkg, _, _, excludePending=true).
func (s *Store) GetSourceFiles(ctx context.Context, packageID int) ([]model.SourceFile, error) {
	const q = `
		SELECT uuid, name, size, file_type, s3_bucket, s3_key
		FROM files
		WHERE package_id = @package_id
		  AND object_type = 'Source'
		  AND (uploaded_state IS NULL OR uploaded_state = 'UPLOADED')
	`
	rows, err := s.conn.Query(ctx, q, pgx.NamedArgs{"package_id": packageID})
	if err != nil {
		return nil, fmt.Errorf("query files for package %d: %w", packageID, err)
	}
	defer rows.Close()

	var out []model.SourceFile
	for rows.Next() {
		var (
			uuid     string
			name     string
			size     int64
			fileType string
			bucket   string
			key      string
		)
		if err := rows.Scan(&uuid, &name, &size, &fileType, &bucket, &key); err != nil {
			return nil, fmt.Errorf("scan files row: %w", err)
		}
		out = append(out, model.NewSourceFile(uuid, name, size, fileType, bucket, key))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate files: %w", err)
	}
	return out, nil
}
