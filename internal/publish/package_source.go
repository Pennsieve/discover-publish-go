package publish

import (
	"context"

	"github.com/pennsieve/discover-publish-go/internal/store"
)

// WalkPackages returns every (non-deleted) package in a dataset paired with
// the path of parent-package names. Mirrors the Scala PackagesSource.
func WalkPackages(ctx context.Context, s *store.Store, datasetID int) ([]PackageWithPath, error) {
	return s.ExportAllPackages(ctx, datasetID)
}
