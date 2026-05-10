package publish

import (
	"fmt"

	"github.com/pennsieve/discover-publish-go/internal/shared/utils"
)

// File-name constants for the JSON documents the workflow reads/writes.
const (
	PublishAssetsFilename       = "publish.json"
	MetadataAssetsFilename      = "metadata_intermediate_manifest.json"
	OutputFilename              = "outputs.json"
	ManifestFilename            = "manifest.json"
	FileActionsFilename         = "file-actions.json"
	ReadmeFilename              = "readme.md"
	ChangelogFilename           = "changelog.md"
	BannerFilenameJPEG          = "banner.jpg" // base name; copyBanner preserves source extension
	DefaultChangelogContents    = "initial dataset creation"
	DefaultChangelogContentType = "text/plain"
)

// PublishedAssetsKey is the publish-bucket key for publish.json.
// Workflow v5 layout: <publishedDatasetID>/<filename>.
func PublishedAssetsKey(publishedDatasetID int) string {
	return assetKey(publishedDatasetID, PublishAssetsFilename)
}

func MetadataManifestKey(publishedDatasetID int) string {
	return assetKey(publishedDatasetID, MetadataAssetsFilename)
}

func OutputKey(publishedDatasetID int) string {
	return assetKey(publishedDatasetID, OutputFilename)
}

func PublishedManifestKey(publishedDatasetID int) string {
	return assetKey(publishedDatasetID, ManifestFilename)
}

func FileActionsKey(publishedDatasetID int) string {
	return assetKey(publishedDatasetID, FileActionsFilename)
}

// PublicAssetKeyPrefix is the path prefix used inside the public asset
// bucket: <publishedDatasetID>/<version>. Even in v5 the public-bucket
// layout retains the version segment.
func PublicAssetKeyPrefix(publishedDatasetID, version int) string {
	return utils.JoinKeysAll([]string{
		fmt.Sprintf("%d", publishedDatasetID),
		fmt.Sprintf("%d", version),
	})
}

func assetKey(publishedDatasetID int, filename string) string {
	return utils.JoinKeysAll([]string{
		fmt.Sprintf("%d", publishedDatasetID),
		filename,
	})
}
