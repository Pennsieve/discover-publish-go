// Package s3 wraps aws-sdk-go-v2's s3.Client with the operations that the
// publish workflow needs: requester-pays-aware GetObject/PutObject/Copy/Delete,
// multipart copy for large objects, GetObjectAttributes-based size lookup,
// and a paginated total-size aggregator.
package s3

import (
	"bytes"
	"context"
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// Client is the publish workflow's view of S3.
type Client struct {
	api              S3API
	chunkSize        int64
	chunkParallelism int
}

// S3API is the subset of *awss3.Client our wrapper uses. Defining it as an
// interface lets unit tests substitute a fake.
type S3API interface {
	GetObject(ctx context.Context, in *awss3.GetObjectInput, opts ...func(*awss3.Options)) (*awss3.GetObjectOutput, error)
	PutObject(ctx context.Context, in *awss3.PutObjectInput, opts ...func(*awss3.Options)) (*awss3.PutObjectOutput, error)
	CopyObject(ctx context.Context, in *awss3.CopyObjectInput, opts ...func(*awss3.Options)) (*awss3.CopyObjectOutput, error)
	DeleteObject(ctx context.Context, in *awss3.DeleteObjectInput, opts ...func(*awss3.Options)) (*awss3.DeleteObjectOutput, error)
	GetObjectAttributes(ctx context.Context, in *awss3.GetObjectAttributesInput, opts ...func(*awss3.Options)) (*awss3.GetObjectAttributesOutput, error)
	ListObjectsV2(ctx context.Context, in *awss3.ListObjectsV2Input, opts ...func(*awss3.Options)) (*awss3.ListObjectsV2Output, error)
	CreateMultipartUpload(ctx context.Context, in *awss3.CreateMultipartUploadInput, opts ...func(*awss3.Options)) (*awss3.CreateMultipartUploadOutput, error)
	UploadPartCopy(ctx context.Context, in *awss3.UploadPartCopyInput, opts ...func(*awss3.Options)) (*awss3.UploadPartCopyOutput, error)
	CompleteMultipartUpload(ctx context.Context, in *awss3.CompleteMultipartUploadInput, opts ...func(*awss3.Options)) (*awss3.CompleteMultipartUploadOutput, error)
	AbortMultipartUpload(ctx context.Context, in *awss3.AbortMultipartUploadInput, opts ...func(*awss3.Options)) (*awss3.AbortMultipartUploadOutput, error)
}

// NewFromConfig builds a Client backed by a real AWS S3 client.
func NewFromConfig(awsCfg aws.Config, chunkSize int64, chunkParallelism int) *Client {
	api := awss3.NewFromConfig(awsCfg)
	return &Client{api: api, chunkSize: chunkSize, chunkParallelism: chunkParallelism}
}

// New wraps an existing S3API (used by tests).
func New(api S3API, chunkSize int64, chunkParallelism int) *Client {
	return &Client{api: api, chunkSize: chunkSize, chunkParallelism: chunkParallelism}
}

func payerOf(requesterPays bool) types.RequestPayer {
	if requesterPays {
		return types.RequestPayerRequester
	}
	return ""
}

// GetObject downloads the entire object body. Used for the small JSON
// documents we read (publish.json, manifest.json, metadata_intermediate_manifest.json).
func (c *Client) GetObject(ctx context.Context, bucket, key string, requesterPays bool) ([]byte, error) {
	out, err := c.api.GetObject(ctx, &awss3.GetObjectInput{
		Bucket:       &bucket,
		Key:          &key,
		RequestPayer: payerOf(requesterPays),
	})
	if err != nil {
		return nil, fmt.Errorf("get object s3://%s/%s: %w", bucket, key, err)
	}
	defer out.Body.Close()
	body, err := io.ReadAll(out.Body)
	if err != nil {
		return nil, fmt.Errorf("read object s3://%s/%s: %w", bucket, key, err)
	}
	return body, nil
}

// PutObjectJSON writes a JSON document. Returns the new VersionId, if the
// bucket is versioned.
func (c *Client) PutObjectJSON(ctx context.Context, bucket, key string, payload []byte, requesterPays bool) (*string, error) {
	contentType := "application/json"
	out, err := c.api.PutObject(ctx, &awss3.PutObjectInput{
		Bucket:        &bucket,
		Key:           &key,
		Body:          bytes.NewReader(payload),
		ContentType:   &contentType,
		RequestPayer:  payerOf(requesterPays),
	})
	if err != nil {
		return nil, fmt.Errorf("put json s3://%s/%s: %w", bucket, key, err)
	}
	return out.VersionId, nil
}

// PutBytes writes an opaque byte payload, used by the get-or-create-changelog
// fallback to upload the default changelog text. Bucket is the publish
// bucket so requesterPays is set by the caller.
func (c *Client) PutBytes(ctx context.Context, bucket, key string, payload []byte, contentType string, requesterPays bool) (*string, error) {
	out, err := c.api.PutObject(ctx, &awss3.PutObjectInput{
		Bucket:       &bucket,
		Key:          &key,
		Body:         bytes.NewReader(payload),
		ContentType:  &contentType,
		RequestPayer: payerOf(requesterPays),
	})
	if err != nil {
		return nil, fmt.Errorf("put bytes s3://%s/%s: %w", bucket, key, err)
	}
	return out.VersionId, nil
}

// HeadSize returns the size of an object via GetObjectAttributes. Mirrors
// MultipartUploader.getObjectSize in Scala. The Scala code always passes
// request-payer here because it's only called against the publish bucket
// (and the source for asset copies); we expose the flag for clarity.
func (c *Client) HeadSize(ctx context.Context, bucket, key string, versionID *string, requesterPays bool) (int64, error) {
	in := &awss3.GetObjectAttributesInput{
		Bucket:           &bucket,
		Key:              &key,
		VersionId:        versionID,
		ObjectAttributes: []types.ObjectAttributes{types.ObjectAttributesObjectSize},
		RequestPayer:     payerOf(requesterPays),
	}
	out, err := c.api.GetObjectAttributes(ctx, in)
	if err != nil {
		return 0, fmt.Errorf("get object attributes s3://%s/%s: %w", bucket, key, err)
	}
	if out.ObjectSize == nil {
		return 0, fmt.Errorf("object size missing for s3://%s/%s", bucket, key)
	}
	return *out.ObjectSize, nil
}

// Copy performs a server-side copy. For objects below the SinglePartCopyThreshold
// it uses a single CopyObject; otherwise it falls back to multipart.
func (c *Client) Copy(ctx context.Context, req CopyRequest) (CompletedCopy, error) {
	size, err := c.HeadSize(ctx, req.SourceBucket, req.SourceKey, req.SourceVersionID, true)
	if err != nil {
		return CompletedCopy{}, err
	}
	if size >= SinglePartCopyThreshold {
		return c.multipartCopy(ctx, size, req)
	}
	return c.singlePartCopy(ctx, req)
}

// singlePartCopy issues one CopyObject call. Always sets request-payer because
// the Scala code uses this strategy for both asset copies (which don't need
// it) and source-file copies (which do). The Scala MultipartUploader sets
// RequestPayer.REQUESTER unconditionally; we keep that exact behavior.
func (c *Client) singlePartCopy(ctx context.Context, req CopyRequest) (CompletedCopy, error) {
	src := encodeCopySource(req.SourceBucket, req.SourceKey, req.SourceVersionID)
	out, err := c.api.CopyObject(ctx, &awss3.CopyObjectInput{
		Bucket:            &req.DestinationBucket,
		Key:               &req.DestinationKey,
		CopySource:        &src,
		ChecksumAlgorithm: types.ChecksumAlgorithmSha256,
		RequestPayer:      types.RequestPayerRequester,
	})
	if err != nil {
		return CompletedCopy{}, fmt.Errorf("copy object: %w", err)
	}
	completed := CompletedCopy{
		Bucket:    req.DestinationBucket,
		Key:       req.DestinationKey,
		VersionID: derefString(out.VersionId),
		Operation: CopyOpSinglePart,
	}
	if out.CopyObjectResult != nil {
		completed.ETag = derefString(out.CopyObjectResult.ETag)
		completed.SHA256 = derefString(out.CopyObjectResult.ChecksumSHA256)
	}
	return completed, nil
}

// CopyAsset performs a single-part CopyObject without setting request-payer.
// Used for copies that target the public asset bucket, which is not
// requester-pays. Also used as the source bucket for asset copies (which
// IS the publish bucket — we need request-payer there). The caller picks.
func (c *Client) CopyAsset(ctx context.Context, req CopyRequest, requesterPays bool) (CompletedCopy, error) {
	src := encodeCopySource(req.SourceBucket, req.SourceKey, req.SourceVersionID)
	out, err := c.api.CopyObject(ctx, &awss3.CopyObjectInput{
		Bucket:       &req.DestinationBucket,
		Key:          &req.DestinationKey,
		CopySource:   &src,
		RequestPayer: payerOf(requesterPays),
	})
	if err != nil {
		return CompletedCopy{}, fmt.Errorf("copy asset: %w", err)
	}
	completed := CompletedCopy{
		Bucket:    req.DestinationBucket,
		Key:       req.DestinationKey,
		VersionID: derefString(out.VersionId),
		Operation: CopyOpSinglePart,
	}
	if out.CopyObjectResult != nil {
		completed.ETag = derefString(out.CopyObjectResult.ETag)
	}
	return completed, nil
}

// DeleteObject removes a single object. Used by Delete actions.
func (c *Client) DeleteObject(ctx context.Context, bucket, key string, versionID *string, requesterPays bool) error {
	_, err := c.api.DeleteObject(ctx, &awss3.DeleteObjectInput{
		Bucket:       &bucket,
		Key:          &key,
		VersionId:    versionID,
		RequestPayer: payerOf(requesterPays),
	})
	if err != nil {
		return fmt.Errorf("delete s3://%s/%s: %w", bucket, key, err)
	}
	return nil
}

// ListBucketTotalSize sums the size of every object under prefix. Used by
// finalize to compute the dataset's total size for outputs.json.
func (c *Client) ListBucketTotalSize(ctx context.Context, bucket, prefix string, requesterPays bool) (int64, error) {
	var total int64
	var continuation *string
	for {
		out, err := c.api.ListObjectsV2(ctx, &awss3.ListObjectsV2Input{
			Bucket:            &bucket,
			Prefix:            &prefix,
			ContinuationToken: continuation,
			RequestPayer:      payerOf(requesterPays),
		})
		if err != nil {
			return 0, fmt.Errorf("list objects s3://%s/%s: %w", bucket, prefix, err)
		}
		for _, obj := range out.Contents {
			if obj.Size != nil {
				total += *obj.Size
			}
		}
		if out.IsTruncated == nil || !*out.IsTruncated {
			break
		}
		continuation = out.NextContinuationToken
	}
	return total, nil
}
