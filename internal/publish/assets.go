package publish

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/pennsieve/discover-publish-go/internal/extensions"
	"github.com/pennsieve/discover-publish-go/internal/model"
	s3client "github.com/pennsieve/discover-publish-go/internal/shared/clients/s3"
	"github.com/pennsieve/discover-publish-go/internal/shared/utils"
	"github.com/pennsieve/discover-publish-go/internal/store"
)

// CopyBanner copies the dataset banner asset to both the public asset bucket
// and the publish bucket. Returns the public-bucket key (used in the
// PublishAssetResult.bannerKey field) and a FileManifest entry for the
// publish-bucket copy.
func (c *Container) CopyBanner(ctx context.Context) (string, FileManifest, error) {
	asset, err := c.Store.GetBanner(ctx, c.Cfg.DatasetID)
	if err != nil {
		if errors.Is(err, store.ErrDatasetBannerMissing) {
			return "", FileManifest{}, fmt.Errorf("dataset has no banner image")
		}
		return "", FileManifest{}, err
	}

	// Preserve the source extension on the published banner name. Mirrors
	// `splitFileName(banner.name)._2` in the Scala copyBanner.
	_, ext := extensions.SplitFileName(asset.Name)
	bannerName := "banner" + ext

	publicAssetsKey := utils.JoinKeys(PublicAssetKeyPrefix(c.Cfg.PublishedDatasetID, c.Cfg.Version), bannerName)
	publishKey := utils.JoinKeys(c.Cfg.S3Key, bannerName)

	// Copy to public asset bucket (NOT requester-pays).
	publicAssetsBucketKey := utils.JoinKeys(c.Cfg.S3.AssetKeyPrefix, publicAssetsKey)
	if _, err := c.S3.CopyAsset(ctx, s3client.CopyRequest{
		SourceBucket:      asset.S3Bucket,
		SourceKey:         asset.S3Key,
		DestinationBucket: c.Cfg.S3.AssetBucket,
		DestinationKey:    publicAssetsBucketKey,
	}, false); err != nil {
		return "", FileManifest{}, fmt.Errorf("copy banner to asset bucket: %w", err)
	}

	// Copy to publish bucket (requester-pays).
	completed, err := c.S3.CopyAsset(ctx, s3client.CopyRequest{
		SourceBucket:      asset.S3Bucket,
		SourceKey:         asset.S3Key,
		DestinationBucket: c.Cfg.S3Bucket,
		DestinationKey:    publishKey,
	}, true)
	if err != nil {
		return "", FileManifest{}, fmt.Errorf("copy banner to publish bucket: %w", err)
	}

	size, err := c.S3.HeadSize(ctx, asset.S3Bucket, asset.S3Key, nil, false)
	if err != nil {
		return "", FileManifest{}, fmt.Errorf("size banner: %w", err)
	}

	versionID := completed.VersionID
	manifest := FileManifest{
		Name:        bannerName,
		Path:        bannerName,
		Size:        size,
		FileType:    LookupFileType(strings.ToLower(ext)),
		S3VersionID: &versionID,
	}
	return publicAssetsKey, manifest, nil
}

// CopyReadme copies the dataset README to both buckets and returns the
// public-bucket key + FileManifest for the publish-bucket copy.
func (c *Container) CopyReadme(ctx context.Context) (string, FileManifest, error) {
	asset, err := c.Store.GetReadme(ctx, c.Cfg.DatasetID)
	if err != nil {
		if errors.Is(err, store.ErrDatasetReadmeMissing) {
			return "", FileManifest{}, fmt.Errorf("dataset has no readme")
		}
		return "", FileManifest{}, err
	}

	publicAssetsKey := utils.JoinKeys(PublicAssetKeyPrefix(c.Cfg.PublishedDatasetID, c.Cfg.Version), ReadmeFilename)
	publishKey := utils.JoinKeys(c.Cfg.S3Key, ReadmeFilename)

	if _, err := c.S3.CopyAsset(ctx, s3client.CopyRequest{
		SourceBucket:      asset.S3Bucket,
		SourceKey:         asset.S3Key,
		DestinationBucket: c.Cfg.S3.AssetBucket,
		DestinationKey:    utils.JoinKeys(c.Cfg.S3.AssetKeyPrefix, publicAssetsKey),
	}, false); err != nil {
		return "", FileManifest{}, fmt.Errorf("copy readme to asset bucket: %w", err)
	}
	completed, err := c.S3.CopyAsset(ctx, s3client.CopyRequest{
		SourceBucket:      asset.S3Bucket,
		SourceKey:         asset.S3Key,
		DestinationBucket: c.Cfg.S3Bucket,
		DestinationKey:    publishKey,
	}, true)
	if err != nil {
		return "", FileManifest{}, fmt.Errorf("copy readme to publish bucket: %w", err)
	}

	size, err := c.S3.HeadSize(ctx, asset.S3Bucket, asset.S3Key, nil, false)
	if err != nil {
		return "", FileManifest{}, fmt.Errorf("size readme: %w", err)
	}

	versionID := completed.VersionID
	manifest := FileManifest{
		Name:        ReadmeFilename,
		Path:        ReadmeFilename,
		Size:        size,
		FileType:    FileTypeMarkdown,
		S3VersionID: &versionID,
	}
	return publicAssetsKey, manifest, nil
}

// CopyChangelog ensures the dataset has a changelog asset (creating a
// default placeholder if missing) and copies it to both buckets.
func (c *Container) CopyChangelog(ctx context.Context) (string, FileManifest, error) {
	asset, err := c.Store.GetOrCreateChangelog(
		ctx,
		c.PgConn,
		c.Cfg.OrganizationID,
		c.Cfg.DatasetID,
		c.Cfg.S3Bucket, // default bucket for new asset == publish bucket
		ChangelogFilename,
		func(asset model.DatasetAsset) error {
			// Upload the default changelog text to publish bucket
			// (requester-pays).
			_, err := c.S3.PutBytes(
				ctx,
				asset.S3Bucket, asset.S3Key,
				[]byte(DefaultChangelogContents),
				DefaultChangelogContentType,
				true,
			)
			return err
		},
	)
	if err != nil {
		return "", FileManifest{}, fmt.Errorf("get-or-create changelog: %w", err)
	}

	publicAssetsKey := utils.JoinKeys(PublicAssetKeyPrefix(c.Cfg.PublishedDatasetID, c.Cfg.Version), ChangelogFilename)
	publishKey := utils.JoinKeys(c.Cfg.S3Key, ChangelogFilename)

	if _, err := c.S3.CopyAsset(ctx, s3client.CopyRequest{
		SourceBucket:      asset.S3Bucket,
		SourceKey:         asset.S3Key,
		DestinationBucket: c.Cfg.S3.AssetBucket,
		DestinationKey:    utils.JoinKeys(c.Cfg.S3.AssetKeyPrefix, publicAssetsKey),
	}, false); err != nil {
		return "", FileManifest{}, fmt.Errorf("copy changelog to asset bucket: %w", err)
	}
	completed, err := c.S3.CopyAsset(ctx, s3client.CopyRequest{
		SourceBucket:      asset.S3Bucket,
		SourceKey:         asset.S3Key,
		DestinationBucket: c.Cfg.S3Bucket,
		DestinationKey:    publishKey,
	}, true)
	if err != nil {
		return "", FileManifest{}, fmt.Errorf("copy changelog to publish bucket: %w", err)
	}

	size, err := c.S3.HeadSize(ctx, asset.S3Bucket, asset.S3Key, nil, true)
	if err != nil {
		return "", FileManifest{}, fmt.Errorf("size changelog: %w", err)
	}

	versionID := completed.VersionID
	manifest := FileManifest{
		Name:        ChangelogFilename,
		Path:        ChangelogFilename,
		Size:        size,
		FileType:    FileTypeMarkdown,
		S3VersionID: &versionID,
	}
	return publicAssetsKey, manifest, nil
}

