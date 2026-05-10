package publish

import (
	"context"
	"fmt"
	"sync"
	"time"

	s3client "github.com/pennsieve/discover-publish-go/internal/shared/clients/s3"
)

// ActionExecutor abstracts the S3 ops used by ExecuteFileActions, so unit
// tests can substitute fakes.
type ActionExecutor interface {
	Copy(ctx context.Context, req s3client.CopyRequest) (s3client.CompletedCopy, error)
	DeleteObject(ctx context.Context, bucket, key string, versionID *string, requesterPays bool) error
}

// retryAttempts and retryDelay mirror the Scala values
// (akka.pattern.retry attempts=5 delay=5.second).
const (
	retryAttempts = 5
	retryDelay    = 5 * time.Second
)

// ExecuteFileActions runs every action in `actions` against S3 in parallel,
// up to `fileParallelism` workers. Returns the actions augmented with the
// S3 version-id and SHA256 produced by each Copy. Order in the returned
// slice is not stable. Mirrors com.pennsieve.publish.ExecuteS3ObjectActions.
func ExecuteFileActions(
	ctx context.Context,
	exec ActionExecutor,
	actions []FileAction,
	fileParallelism int,
) ([]FileAction, error) {
	if fileParallelism < 1 {
		fileParallelism = 1
	}
	jobs := make(chan FileAction)
	results := make(chan executedAction)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var wg sync.WaitGroup
	for i := 0; i < fileParallelism; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for a := range jobs {
				out, err := executeOne(ctx, exec, a)
				select {
				case results <- executedAction{action: out, err: err}:
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	go func() {
		defer close(jobs)
		for _, a := range actions {
			select {
			case jobs <- a:
			case <-ctx.Done():
				return
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	out := make([]FileAction, 0, len(actions))
	var firstErr error
	for r := range results {
		if r.err != nil && firstErr == nil {
			firstErr = r.err
			cancel() // stop further work
			continue
		}
		if r.err != nil {
			continue
		}
		out = append(out, r.action)
	}
	if firstErr != nil {
		return nil, firstErr
	}
	return out, nil
}

type executedAction struct {
	action FileAction
	err    error
}

func executeOne(ctx context.Context, exec ActionExecutor, a FileAction) (FileAction, error) {
	switch a.Kind {
	case ActionCopy:
		return retryFn(ctx, func() (FileAction, error) {
			completed, err := exec.Copy(ctx, s3client.CopyRequest{
				SourceBucket:      a.File.S3Bucket,
				SourceKey:         a.File.S3Key,
				DestinationBucket: a.ToBucket,
				DestinationKey:    a.CopyToKey(),
			})
			if err != nil {
				return a, err
			}
			version := completed.VersionID
			sha := completed.SHA256
			a.S3VersionID = &version
			a.SHA256 = &sha
			return a, nil
		})
	case ActionDelete:
		return retryFn(ctx, func() (FileAction, error) {
			err := exec.DeleteObject(ctx, a.FromBucket, a.DeleteFromKey(), nil, true)
			return a, err
		})
	case ActionKeep:
		return a, nil
	default:
		return a, fmt.Errorf("unknown action kind: %d", a.Kind)
	}
}

// retryFn invokes fn up to retryAttempts times, sleeping retryDelay between
// attempts. Honors context cancellation.
func retryFn(ctx context.Context, fn func() (FileAction, error)) (FileAction, error) {
	var last error
	for i := 0; i < retryAttempts; i++ {
		if ctx.Err() != nil {
			return FileAction{}, ctx.Err()
		}
		out, err := fn()
		if err == nil {
			return out, nil
		}
		last = err
		if i == retryAttempts-1 {
			break
		}
		select {
		case <-time.After(retryDelay):
		case <-ctx.Done():
			return FileAction{}, ctx.Err()
		}
	}
	return FileAction{}, fmt.Errorf("after %d attempts: %w", retryAttempts, last)
}
