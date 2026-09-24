package publish

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	smithy "github.com/aws/smithy-go"
)

// jsonMarshalDropNulls renders v as JSON with 2-space indent. The drop-null
// behavior we need for compatibility with Scala's `dropNullValues = true`
// printer is achieved by struct tags (omitempty + *T pointers for nullable
// fields). encoding/json does not emit `"key": null` for *T fields with
// omitempty when the pointer is nil.
func jsonMarshalDropNulls(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	// json.Encoder.Encode appends a trailing newline; trim to match the
	// Scala output (the Circe printer does not emit one).
	out := buf.Bytes()
	if len(out) > 0 && out[len(out)-1] == '\n' {
		out = out[:len(out)-1]
	}
	return out, nil
}

// UploadFileActionsList writes file-actions.json to the publish bucket.
// Used as a crash-recovery breadcrumb so the cleanup lambda can roll back
// in-flight copies if the publish fails.
func (c *Container) UploadFileActionsList(ctx context.Context, actions []FileAction) error {
	list := FileActionListFrom(actions)
	payload, err := jsonMarshalDropNulls(list)
	if err != nil {
		return fmt.Errorf("marshal file-actions.json: %w", err)
	}
	_, err = c.S3.PutObjectJSON(ctx, c.Cfg.S3Bucket, FileActionsKey(c.Cfg.PublishedDatasetID), payload, true)
	return err
}

// UploadPublishAssetResult writes publish.json to the publish bucket.
func (c *Container) UploadPublishAssetResult(ctx context.Context, r PublishAssetResult) error {
	payload, err := jsonMarshalDropNulls(r)
	if err != nil {
		return fmt.Errorf("marshal publish.json: %w", err)
	}
	_, err = c.S3.PutObjectJSON(ctx, c.Cfg.S3Bucket, PublishedAssetsKey(c.Cfg.PublishedDatasetID), payload, true)
	return err
}

// UploadOutputs writes outputs.json to the publish bucket.
func (c *Container) UploadOutputs(ctx context.Context, r TempPublishResults) error {
	payload, err := jsonMarshalDropNulls(r)
	if err != nil {
		return fmt.Errorf("marshal outputs.json: %w", err)
	}
	_, err = c.S3.PutObjectJSON(ctx, c.Cfg.S3Bucket, OutputKey(c.Cfg.PublishedDatasetID), payload, true)
	return err
}

// UploadManifest writes manifest.json to the publish bucket and returns the
// new VersionID, if any.
func (c *Container) UploadManifest(ctx context.Context, m DatasetMetadataV5) (*string, error) {
	payload, err := jsonMarshalDropNulls(m)
	if err != nil {
		return nil, fmt.Errorf("marshal manifest.json: %w", err)
	}
	key := strings.TrimRight(c.Cfg.S3Key, "/") + "/" + ManifestFilename
	return c.S3.PutObjectJSON(ctx, c.Cfg.S3Bucket, key, payload, true)
}

// DownloadPublishAssetResult reads publish.json from the publish bucket.
func (c *Container) DownloadPublishAssetResult(ctx context.Context) (*PublishAssetResult, error) {
	body, err := c.S3.GetObject(ctx, c.Cfg.S3Bucket, PublishedAssetsKey(c.Cfg.PublishedDatasetID), true)
	if err != nil {
		return nil, err
	}
	var r PublishAssetResult
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("decode publish.json: %w", err)
	}
	return &r, nil
}

// DownloadMetadataManifest reads metadata_intermediate_manifest.json from the
// publish bucket. A missing object is treated as an empty result, matching
// Scala's ExportedMetadataResult.empty() fallback.
func (c *Container) DownloadMetadataManifest(ctx context.Context) (ExportedMetadataResult, error) {
	body, err := c.S3.GetObject(ctx, c.Cfg.S3Bucket, MetadataManifestKey(c.Cfg.PublishedDatasetID), true)
	if err != nil {
		if isNoSuchKey(err) {
			return ExportedMetadataResult{}, nil
		}
		return ExportedMetadataResult{}, err
	}
	var r ExportedMetadataResult
	if err := json.Unmarshal(body, &r); err != nil {
		return ExportedMetadataResult{}, fmt.Errorf("decode metadata manifest: %w", err)
	}
	return r, nil
}

// DownloadDatasetManifest reads the prior published manifest.json from the
// publish bucket (only when ExpectPrev is true). Returns an empty
// DatasetMetadataV5 when ExpectPrev is false.
func (c *Container) DownloadDatasetManifest(ctx context.Context) (DatasetMetadataV5, error) {
	if !c.Cfg.ExpectPrev {
		return DatasetMetadataV5{}, nil
	}
	body, err := c.S3.GetObject(ctx, c.Cfg.S3Bucket, PublishedManifestKey(c.Cfg.PublishedDatasetID), true)
	if err != nil {
		return DatasetMetadataV5{}, err
	}
	var r DatasetMetadataV5
	if err := json.Unmarshal(body, &r); err != nil {
		return DatasetMetadataV5{}, fmt.Errorf("decode previous manifest: %w", err)
	}
	return r, nil
}

// isNoSuchKey reports whether err corresponds to S3 NoSuchKey or 404.
func isNoSuchKey(err error) bool {
	if err == nil {
		return false
	}
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.ErrorCode() {
		case "NoSuchKey", "NotFound":
			return true
		}
	}
	// Fall back to substring check; some client errors don't implement APIError cleanly.
	msg := err.Error()
	return strings.Contains(msg, "NoSuchKey") || strings.Contains(msg, "404")
}
