package publish

import (
	"context"
	"fmt"
	"strconv"

	"github.com/google/uuid"
)

// PublishAssets runs the v5 publish-assets step end-to-end:
//
//  1. Load the previous manifest (if expectPrev) and trim out files that
//     don't belong to a package (banner/readme/changelog/manifest itself).
//  2. Walk the dataset's packages and resolve their source files.
//  3. Diff prev vs current → copy/keep/delete actions.
//  4. Upload file-actions.json (cleanup-lambda breadcrumb).
//  5. Execute the actions in parallel.
//  6. Copy banner/readme/changelog to both buckets.
//  7. Assemble PublishAssetResult and upload to publish.json.
//
// Mirrors com.pennsieve.publish.Publish.publishAssets5x.
func PublishAssets(ctx context.Context, c *Container) error {
	// 1) prior manifest (filtered to package-attached files)
	prev, err := c.DownloadDatasetManifest(ctx)
	if err != nil {
		return fmt.Errorf("download previous manifest: %w", err)
	}
	prevPackageFiles := filterPackageAttached(prev.Files)

	// 2) walk packages → resolve source files
	pkgs, err := WalkPackages(ctx, c.Store, c.Cfg.DatasetID)
	if err != nil {
		return fmt.Errorf("walk packages: %w", err)
	}
	ignoreFiles, err := c.Store.GetIgnoreFiles(ctx, c.Cfg.DatasetID)
	if err != nil {
		return fmt.Errorf("load ignore files: %w", err)
	}
	pkgFiles, err := BuildPackageFiles(ctx, c.Store, ignoreFiles, pkgs)
	if err != nil {
		return fmt.Errorf("build package files: %w", err)
	}
	current := manifestsFromPackageFiles(pkgFiles)

	// 3) diff
	actions := ComputeFileActions(prevPackageFiles, current, pkgFiles, c.Cfg.S3Bucket, c.Cfg.S3Key)

	// 4) crash-recovery breadcrumb
	if err := c.UploadFileActionsList(ctx, actions); err != nil {
		return fmt.Errorf("upload file-actions.json: %w", err)
	}

	// 5) execute
	executed, err := ExecuteFileActions(ctx, c.S3, actions, c.Cfg.S3.CopyFileParallelism)
	if err != nil {
		return fmt.Errorf("execute actions: %w", err)
	}

	packageManifests, externalIDMap := buildResultIndex(executed)

	// 6) banner / readme / changelog
	bannerKey, bannerManifest, err := c.CopyBanner(ctx)
	if err != nil {
		return err
	}
	readmeKey, readmeManifest, err := c.CopyReadme(ctx)
	if err != nil {
		return err
	}
	changelogKey, changelogManifest, err := c.CopyChangelog(ctx)
	if err != nil {
		return err
	}

	// 7) publish.json
	result := PublishAssetResult{
		ExternalIDToPackagePath: externalIDMap,
		PackageManifests:        packageManifests,
		BannerKey:               bannerKey,
		BannerManifest:          FileManifestWithID{FileManifest: bannerManifest},
		ReadmeKey:               readmeKey,
		ReadmeManifest:          FileManifestWithID{FileManifest: readmeManifest},
		ChangelogKey:            changelogKey,
		ChangelogManifest:       FileManifestWithID{FileManifest: changelogManifest},
	}
	if err := c.UploadPublishAssetResult(ctx, result); err != nil {
		return fmt.Errorf("upload publish.json: %w", err)
	}
	return nil
}

// filterPackageAttached drops manifest entries whose sourcePackageId is
// empty/nil — those are banner/readme/changelog/manifest itself, which the
// diff doesn't apply to.
func filterPackageAttached(in []FileManifest) []FileManifest {
	out := make([]FileManifest, 0, len(in))
	for _, m := range in {
		if m.SourcePackageID == nil || *m.SourcePackageID == "" {
			continue
		}
		out = append(out, m)
	}
	return out
}

// manifestsFromPackageFiles materializes one FileManifest per current
// PackageFile. Used as the "current" side of ComputeFileActions's diff.
func manifestsFromPackageFiles(pfs []PackageFile) []FileManifest {
	out := make([]FileManifest, 0, len(pfs))
	for _, pf := range pfs {
		nodeID := pf.Package.NodeID
		out = append(out, FileManifest{
			Name:            pf.File.Name,
			Path:            pf.FileKey,
			Size:            pf.File.Size,
			FileType:        FileType(pf.File.FileType),
			SourcePackageID: &nodeID,
		})
	}
	return out
}

// buildResultIndex aggregates the executed actions into the PackageManifests
// list and the PackageExternalIDMap that publish.json needs. KeepActions and
// CopyActions both contribute; DeleteActions are skipped.
func buildResultIndex(actions []FileAction) ([]FileManifestWithID, PackageExternalIDMap) {
	manifests := make([]FileManifestWithID, 0, len(actions))
	idMap := make(PackageExternalIDMap, 2*len(actions))

	for _, a := range actions {
		if a.Pkg == nil || a.File == nil {
			continue // delete actions or anomalies
		}
		nodeID := a.Pkg.NodeID
		entry := FileManifest{
			Name:            a.File.Name,
			Path:            a.FileKey,
			Size:            a.File.Size,
			FileType:        FileType(a.File.FileType),
			SourcePackageID: &nodeID,
			S3VersionID:     a.S3VersionID,
			SHA256:          a.SHA256,
		}
		if id, err := uuid.Parse(a.File.UUID); err == nil {
			entry.ID = &id
		}
		manifests = append(manifests, FileManifestWithID{FileManifest: entry})
		// Record both node-id and stringified int-id keys → packageKey.
		idMap[a.Pkg.NodeID] = a.PackageKey
		idMap[strconv.Itoa(a.Pkg.ID)] = a.PackageKey
	}

	return manifests, idMap
}
