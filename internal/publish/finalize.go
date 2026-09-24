package publish

import (
	"context"
	"fmt"
	"time"
)

// Finalize runs the v5 finalize step:
//
//  1. Download publish.json (PublishAssetResult).
//  2. Download metadata_intermediate_manifest.json (optional, written by
//     metadata-publish).
//  3. Build the final DatasetMetadataV5 file list:
//     banner + readme + changelog + metadata + package manifests, sorted.
//  4. Run the size-counting-own-size fixed point so the manifest entry for
//     manifest.json contains the right `size`.
//  5. Upload manifest.json (capturing the new VersionID).
//  6. List the publish bucket under s3Key, sum the sizes for totalSize.
//  7. Upload outputs.json.
//
// Mirrors com.pennsieve.publish.Publish.finalizeDataset.
func Finalize(ctx context.Context, c *Container) error {
	assets, err := c.DownloadPublishAssetResult(ctx)
	if err != nil {
		return fmt.Errorf("download publish.json: %w", err)
	}
	metadata, err := c.DownloadMetadataManifest(ctx)
	if err != nil {
		return fmt.Errorf("download metadata manifest: %w", err)
	}

	files := make([]FileManifest, 0, 3+len(metadata.Manifests)+len(assets.PackageManifests))
	files = append(files, assets.BannerManifest.FileManifest)
	files = append(files, assets.ReadmeManifest.FileManifest)
	files = append(files, assets.ChangelogManifest.FileManifest)
	files = append(files, metadata.Manifests...)
	for _, m := range assets.PackageManifests {
		files = append(files, m.FileManifest)
	}

	manifestVersion, err := c.writeManifest(ctx, files)
	if err != nil {
		return err
	}

	totalSize, err := c.S3.ListBucketTotalSize(ctx, c.Cfg.S3Bucket, c.Cfg.S3Key, true)
	if err != nil {
		return fmt.Errorf("compute total size: %w", err)
	}

	out := TempPublishResults{
		ReadmeKey:       assets.ReadmeKey,
		ChangelogKey:    assets.ChangelogKey,
		BannerKey:       assets.BannerKey,
		TotalSize:       totalSize,
		ManifestVersion: manifestVersion,
	}
	if err := c.UploadOutputs(ctx, out); err != nil {
		return fmt.Errorf("upload outputs.json: %w", err)
	}
	return nil
}

// writeManifest assembles the DatasetMetadataV5 document, fills in the
// self-referential size for manifest.json, uploads it, and returns the
// uploaded object's VersionID.
func (c *Container) writeManifest(ctx context.Context, manifests []FileManifest) (*string, error) {
	// Self-describing entry — placeholder size, fixed up below.
	selfEntry := FileManifest{
		Name:     ManifestFilename,
		Path:     ManifestFilename,
		Size:     0,
		FileType: FileTypeJSON,
	}

	build := func(selfSize int64) DatasetMetadataV5 {
		entries := make([]FileManifest, 0, len(manifests)+1)
		entry := selfEntry
		entry.Size = selfSize
		entries = append(entries, entry)
		entries = append(entries, manifests...)
		SortFileManifests(entries)

		m := NewDatasetMetadataV5()
		m.PennsieveDatasetID = c.Cfg.PublishedDatasetID
		m.Version = c.Cfg.Version
		m.Name = c.Dataset.Name
		if c.Dataset.Description != nil {
			m.Description = *c.Dataset.Description
		}
		orcid := c.Cfg.UserOrcid
		m.Creator = PublishedContributor{
			FirstName: c.Cfg.UserFirstName,
			LastName:  c.Cfg.UserLastName,
			Orcid:     &orcid,
		}
		m.Contributors = c.Contributors
		m.SourceOrganization = c.Cfg.OrganizationName
		m.Keywords = c.Dataset.Tags
		m.DatePublished = FormatPublishDate(time.Now())
		m.License = c.Dataset.License
		m.ID = DOIURL(c.Cfg.DOI)
		if len(c.Collections) > 0 {
			coll := c.Collections
			m.Collections = &coll
		}
		if len(c.ExternalPublications) > 0 {
			ep := c.ExternalPublications
			m.RelatedPublications = &ep
		}
		m.Files = entries
		return m
	}

	// First pass: compute the byte size with a 0-size self entry, then run
	// SizeCountingOwnSize to determine the right value to write.
	unsized := build(0)
	payload, err := jsonMarshalDropNulls(unsized)
	if err != nil {
		return nil, fmt.Errorf("marshal unsized manifest: %w", err)
	}
	// `len(payload) - 1` mirrors the Scala expression
	//   dropNullPrinter(unsizedMetadata.asJson).getBytes("utf-8").length - 1
	// which subtracts one to discount the placeholder "0" character.
	finalSize := SizeCountingOwnSize(len(payload) - 1)

	final := build(int64(finalSize))
	return c.UploadManifest(ctx, final)
}
