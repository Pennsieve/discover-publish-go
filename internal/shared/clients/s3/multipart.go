package s3

import (
	"context"
	"fmt"
	"sort"
	"sync"

	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// CopyOp identifies which copy strategy was used for a CopyRequest.
type CopyOp string

const (
	CopyOpSinglePart CopyOp = "SinglePartCopy"
	CopyOpMultipart  CopyOp = "MultipartCopy"
)

// SinglePartCopyThreshold is the maximum object size S3 will accept for a
// single CopyObject call (5 GiB). Anything at or above this needs multipart.
const SinglePartCopyThreshold int64 = 5 * 1024 * 1024 * 1024

// CopyRequest describes a server-side copy from one S3 location to another.
type CopyRequest struct {
	SourceBucket      string
	SourceKey         string
	SourceVersionID   *string
	DestinationBucket string
	DestinationKey    string
}

// CompletedCopy is the result of a copy operation.
type CompletedCopy struct {
	Bucket    string
	Key       string
	VersionID string
	ETag      string
	SHA256    string
	Operation CopyOp
}

// byteRange formats an HTTP-style range header value for a part copy.
func byteRange(offset, size int64) string {
	return fmt.Sprintf("bytes=%d-%d", offset, offset+size-1)
}

// buildPartRanges returns one bytes=<from>-<to> range per multipart part,
// covering the full object. Mirrors MultipartUploader.parts in Scala.
func buildPartRanges(objectSize, partSize int64) []string {
	if objectSize <= 0 || partSize <= 0 {
		return nil
	}
	out := make([]string, 0, (objectSize+partSize-1)/partSize)
	offset := int64(0)
	remaining := objectSize
	for remaining > partSize {
		out = append(out, byteRange(offset, partSize))
		offset += partSize
		remaining -= partSize
	}
	out = append(out, byteRange(offset, remaining))
	return out
}

// multipartCopy performs an S3 server-side multipart copy of an object whose
// size is known and is at or above the SinglePartCopyThreshold. Parts are
// copied in parallel up to the chunk parallelism configured on the Client.
//
// Mirrors MultipartUploader.multipartCopy in Scala.
func (c *Client) multipartCopy(ctx context.Context, objectSize int64, req CopyRequest) (CompletedCopy, error) {
	parts := buildPartRanges(objectSize, c.chunkSize)
	if len(parts) == 0 {
		return CompletedCopy{}, fmt.Errorf("multipart copy: zero-size object")
	}

	createOut, err := c.api.CreateMultipartUpload(ctx, &awss3.CreateMultipartUploadInput{
		Bucket:            &req.DestinationBucket,
		Key:               &req.DestinationKey,
		ChecksumAlgorithm: types.ChecksumAlgorithmSha256,
		RequestPayer:      types.RequestPayerRequester,
	})
	if err != nil {
		return CompletedCopy{}, fmt.Errorf("create multipart upload: %w", err)
	}
	uploadID := createOut.UploadId

	completedParts := make([]types.CompletedPart, len(parts))
	errs := make(chan error, len(parts))
	sem := make(chan struct{}, c.chunkParallelism)
	var wg sync.WaitGroup

	copySource := encodeCopySource(req.SourceBucket, req.SourceKey, req.SourceVersionID)

	for i, partRange := range parts {
		wg.Add(1)
		i, partRange := i, partRange
		go func() {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				errs <- ctx.Err()
				return
			}
			defer func() { <-sem }()

			partNumber := int32(i + 1)
			out, err := c.api.UploadPartCopy(ctx, &awss3.UploadPartCopyInput{
				Bucket:          &req.DestinationBucket,
				Key:             &req.DestinationKey,
				UploadId:        uploadID,
				PartNumber:      &partNumber,
				CopySource:      &copySource,
				CopySourceRange: &partRange,
				RequestPayer:    types.RequestPayerRequester,
			})
			if err != nil {
				errs <- fmt.Errorf("upload part copy %d: %w", partNumber, err)
				return
			}
			result := out.CopyPartResult
			completedParts[i] = types.CompletedPart{
				ETag:           result.ETag,
				ChecksumSHA256: result.ChecksumSHA256,
				PartNumber:     &partNumber,
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			abortCtx, cancel := context.WithCancel(context.Background())
			defer cancel()
			_, _ = c.api.AbortMultipartUpload(abortCtx, &awss3.AbortMultipartUploadInput{
				Bucket:       &req.DestinationBucket,
				Key:          &req.DestinationKey,
				UploadId:     uploadID,
				RequestPayer: types.RequestPayerRequester,
			})
			return CompletedCopy{}, err
		}
	}

	// CompleteMultipartUpload requires parts in ascending PartNumber order.
	sort.Slice(completedParts, func(i, j int) bool {
		return *completedParts[i].PartNumber < *completedParts[j].PartNumber
	})

	completeOut, err := c.api.CompleteMultipartUpload(ctx, &awss3.CompleteMultipartUploadInput{
		Bucket:          &req.DestinationBucket,
		Key:             &req.DestinationKey,
		UploadId:        uploadID,
		MultipartUpload: &types.CompletedMultipartUpload{Parts: completedParts},
		RequestPayer:    types.RequestPayerRequester,
	})
	if err != nil {
		return CompletedCopy{}, fmt.Errorf("complete multipart upload: %w", err)
	}

	return CompletedCopy{
		Bucket:    req.DestinationBucket,
		Key:       req.DestinationKey,
		VersionID: derefString(completeOut.VersionId),
		ETag:      derefString(completeOut.ETag),
		SHA256:    derefString(completeOut.ChecksumSHA256),
		Operation: CopyOpMultipart,
	}, nil
}

// encodeCopySource formats the CopySource header value, with optional
// versionId qualifier. AWS expects "<bucket>/<key>" (URL-encoded) and
// optionally "?versionId=<id>".
func encodeCopySource(bucket, key string, versionID *string) string {
	src := bucket + "/" + key
	if versionID != nil && *versionID != "" {
		src += "?versionId=" + *versionID
	}
	return src
}

func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
