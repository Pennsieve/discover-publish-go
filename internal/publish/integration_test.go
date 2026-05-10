//go:build integration

package publish_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/pennsieve/discover-publish-go/internal/publish"
	"github.com/pennsieve/discover-publish-go/internal/shared/clients/postgres"
	s3client "github.com/pennsieve/discover-publish-go/internal/shared/clients/s3"
	"github.com/pennsieve/discover-publish-go/internal/shared/config"
	"github.com/pennsieve/discover-publish-go/internal/store"
	"github.com/pennsieve/discover-publish-go/internal/test"
)

const (
	srcBucket      = "src-bucket"
	assetSrcBucket = "asset-src-bucket"
	publishBucket  = "publish-bucket"
	assetBucket    = "asset-bucket"
)

// TestEndToEnd exercises the full publish-assets → finalize flow against a
// docker-compose Postgres + LocalStack S3 stack.
func TestEndToEnd(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	pg := test.PostgresConn(ctx, t)
	defer pg.Close(ctx)
	test.ApplySchemaAndSeed(ctx, t, pg)

	rawS3 := test.LocalS3(ctx, t)
	for _, b := range []string{srcBucket, assetSrcBucket, publishBucket, assetBucket} {
		test.CreateBucket(ctx, t, rawS3, b)
	}
	seedS3Objects(ctx, t, rawS3)

	// SET search_path so unqualified names hit our test schema.
	if err := postgres.SetOrgSearchPath(ctx, pg, 1); err != nil {
		t.Fatalf("set search_path: %v", err)
	}

	cfg := &config.JobConfig{
		PublishAction:            config.ActionPublishAssets,
		WorkflowID:               5,
		ExpectPrev:               false,
		UserID:                   1, UserFirstName: "Ada", UserLastName: "Lovelace", UserOrcid: "0000-0001",
		UserNodeID:         "N:user:1",
		OrganizationID:     1, OrganizationNodeID: "N:org:1", OrganizationName: "Pennsieve",
		DatasetID:          100,
		DatasetNodeID:      "N:dataset:100",
		PublishedDatasetID: 100,
		Version:            1,
		ContributorsJSON:   `[{"first_name":"Ada","last_name":"Lovelace","orcid":"0000-0001"}]`,
		CollectionsJSON:    `[]`,
		ExternalPublicationsJSON: `[]`,
		DOI:      "10.0/test",
		S3Bucket: publishBucket,
		S3Key:    "1/100/", // <publishedDatasetId>/<version>/ for testing
		S3: config.S3Config{
			Region:               "us-east-1",
			AssetBucket:          assetBucket,
			AssetKeyPrefix:       "dataset-assets",
			CopyChunkSize:        4 * 1024 * 1024 * 1024,
			CopyChunkParallelism: 4,
			CopyFileParallelism:  2,
		},
	}

	// Wrap the LocalStack SDK client with our publish workflow's wrapper.
	s3wrap := s3client.New(rawS3, cfg.S3.CopyChunkSize, cfg.S3.CopyChunkParallelism)
	s := store.New(pg)
	c, err := publish.NewContainer(ctx, cfg, pg, s, s3wrap)
	if err != nil {
		t.Fatalf("NewContainer: %v", err)
	}

	// --- publish-assets ---
	if err := publish.PublishAssets(ctx, c); err != nil {
		t.Fatalf("PublishAssets: %v", err)
	}

	// publish.json must exist and decode into a PublishAssetResult that
	// references the expected manifest count.
	var par publish.PublishAssetResult
	mustGetJSON(ctx, t, rawS3, publishBucket, publish.PublishedAssetsKey(cfg.PublishedDatasetID), &par)

	// 3 source files copied: scan_a (single-file flatten), bulk1, bulk2.
	// "ignored.png" should be filtered by ignore-list; "pending_bulk.png"
	// by uploaded_state filter.
	if len(par.PackageManifests) != 3 {
		t.Fatalf("expected 3 PackageManifests; got %d (files=%v)",
			len(par.PackageManifests), keysOf(par.PackageManifests))
	}

	// Confirm the single-file flatten landed at files/ScanFolder/ScanA.png.
	wantPath := "files/ScanFolder/ScanA.png"
	if !findManifestPath(par.PackageManifests, wantPath) {
		t.Errorf("expected manifest entry path=%q in publish.json; got %v",
			wantPath, keysOf(par.PackageManifests))
	}

	// file-actions.json should also exist with 3 actions (3 copies).
	var actions publish.FileActionList
	mustGetJSON(ctx, t, rawS3, publishBucket, publish.FileActionsKey(cfg.PublishedDatasetID), &actions)
	if len(actions.FileActionList) != 3 {
		t.Fatalf("expected 3 file actions; got %d", len(actions.FileActionList))
	}

	// Each copied source file should now exist under <s3Key>/files/...
	for _, want := range []string{
		"1/100/files/ScanFolder/ScanA.png",
		"1/100/files/BulkData/bulk1.png",
		"1/100/files/BulkData/bulk2.png",
		"1/100/banner.png",
		"1/100/readme.md",
		"1/100/changelog.md",
	} {
		if !objectExists(ctx, t, rawS3, publishBucket, want) {
			t.Errorf("publish bucket missing %q", want)
		}
	}
	for _, want := range []string{
		"dataset-assets/100/1/banner.png",
		"dataset-assets/100/1/readme.md",
		"dataset-assets/100/1/changelog.md",
	} {
		if !objectExists(ctx, t, rawS3, assetBucket, want) {
			t.Errorf("asset bucket missing %q", want)
		}
	}

	// --- finalize ---
	if err := publish.Finalize(ctx, c); err != nil {
		t.Fatalf("Finalize: %v", err)
	}

	// manifest.json: assert path == "manifest.json" entry's size matches
	// the actual document byte length.
	body := mustGet(ctx, t, rawS3, publishBucket, "1/100/manifest.json")
	var manifest publish.DatasetMetadataV5
	if err := json.Unmarshal(body, &manifest); err != nil {
		t.Fatalf("decode manifest.json: %v", err)
	}
	var selfSize int64
	for _, f := range manifest.Files {
		if f.Path == "manifest.json" {
			selfSize = f.Size
			break
		}
	}
	if selfSize == 0 {
		t.Fatalf("manifest.json has no self-entry")
	}
	if selfSize != int64(len(body)) {
		t.Errorf("manifest self-size=%d; actual document size=%d", selfSize, len(body))
	}

	// outputs.json reflects the totalSize of the publish bucket under s3Key.
	var outputs publish.TempPublishResults
	mustGetJSON(ctx, t, rawS3, publishBucket, publish.OutputKey(cfg.PublishedDatasetID), &outputs)
	if outputs.TotalSize <= 0 {
		t.Errorf("outputs.totalSize should be positive; got %d", outputs.TotalSize)
	}
	if outputs.ManifestVersion == nil {
		t.Errorf("outputs.manifestVersion should be set on a versioned bucket")
	}
}

// seedS3Objects writes the raw source-bucket / asset-source-bucket objects
// that the publish workflow expects to find. Sizes match the seed.sql rows.
func seedS3Objects(ctx context.Context, t *testing.T, c *awss3.Client) {
	t.Helper()
	put := func(bucket, key string, body []byte) {
		_, err := c.PutObject(ctx, &awss3.PutObjectInput{
			Bucket: ptrStr(bucket),
			Key:    ptrStr(key),
			Body:   bytes.NewReader(body),
		})
		if err != nil {
			t.Fatalf("seed s3://%s/%s: %v", bucket, key, err)
		}
	}
	// Sizes match the `size` columns in seed.sql.
	put(srcBucket, "pkg/201/scan_a.png", makeBytes(11))
	put(srcBucket, "pkg/202/bulk1.png", makeBytes(22))
	put(srcBucket, "pkg/202/bulk2.png", makeBytes(33))
	put(srcBucket, "pkg/203/ignored.png", makeBytes(44))
	put(assetSrcBucket, "1/100/aaa/banner.png", makeBytes(7))
	put(assetSrcBucket, "1/100/bbb/readme.md", makeBytes(8))
}

func makeBytes(n int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = byte('a' + (i % 26))
	}
	return out
}

func mustGet(ctx context.Context, t *testing.T, c *awss3.Client, bucket, key string) []byte {
	t.Helper()
	out, err := c.GetObject(ctx, &awss3.GetObjectInput{Bucket: ptrStr(bucket), Key: ptrStr(key)})
	if err != nil {
		t.Fatalf("get s3://%s/%s: %v", bucket, key, err)
	}
	defer out.Body.Close()
	buf := new(bytes.Buffer)
	_, _ = buf.ReadFrom(out.Body)
	return buf.Bytes()
}

func mustGetJSON(ctx context.Context, t *testing.T, c *awss3.Client, bucket, key string, v any) {
	t.Helper()
	body := mustGet(ctx, t, c, bucket, key)
	if err := json.Unmarshal(body, v); err != nil {
		t.Fatalf("decode s3://%s/%s: %v\nbody:\n%s", bucket, key, err, body)
	}
}

func objectExists(ctx context.Context, t *testing.T, c *awss3.Client, bucket, key string) bool {
	t.Helper()
	_, err := c.HeadObject(ctx, &awss3.HeadObjectInput{Bucket: ptrStr(bucket), Key: ptrStr(key)})
	if err == nil {
		return true
	}
	if strings.Contains(err.Error(), "NotFound") || strings.Contains(err.Error(), "404") {
		return false
	}
	t.Fatalf("head s3://%s/%s: %v", bucket, key, err)
	return false
}

func keysOf(in []publish.FileManifestWithID) []string {
	out := make([]string, 0, len(in))
	for _, m := range in {
		out = append(out, m.Path)
	}
	return out
}

func findManifestPath(in []publish.FileManifestWithID, want string) bool {
	for _, m := range in {
		if m.Path == want {
			return true
		}
	}
	return false
}

func ptrStr(s string) *string { return &s }

// ensure unused imports are OK
var _ = fmt.Sprintf
