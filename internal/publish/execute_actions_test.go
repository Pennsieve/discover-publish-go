package publish

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	s3client "github.com/pennsieve/discover-publish-go/internal/shared/clients/s3"
)

type fakeExecutor struct {
	mu          sync.Mutex
	copies      []s3client.CopyRequest
	deletes     []string
	copyErr     func(call int) error
	deleteErr   func(call int) error
	copyCalls   int32
	deleteCalls int32
}

func (f *fakeExecutor) Copy(ctx context.Context, req s3client.CopyRequest) (s3client.CompletedCopy, error) {
	n := atomic.AddInt32(&f.copyCalls, 1)
	f.mu.Lock()
	f.copies = append(f.copies, req)
	f.mu.Unlock()
	if f.copyErr != nil {
		if err := f.copyErr(int(n) - 1); err != nil {
			return s3client.CompletedCopy{}, err
		}
	}
	return s3client.CompletedCopy{Bucket: req.DestinationBucket, Key: req.DestinationKey, VersionID: "v1", SHA256: "deadbeef"}, nil
}

func (f *fakeExecutor) DeleteObject(ctx context.Context, bucket, key string, versionID *string, requesterPays bool) error {
	atomic.AddInt32(&f.deleteCalls, 1)
	f.mu.Lock()
	f.deletes = append(f.deletes, bucket+"/"+key)
	f.mu.Unlock()
	if f.deleteErr != nil {
		return f.deleteErr(int(f.deleteCalls) - 1)
	}
	return nil
}

func TestExecuteFileActions_HappyPath(t *testing.T) {
	pkg := Package{ID: 1, NodeID: "N:p:1", Name: "X"}
	src := SourceFile{S3Bucket: "src-bkt", S3Key: "in/a.csv"}
	actions := []FileAction{
		{Kind: ActionCopy, Pkg: &pkg, File: &src, ToBucket: "dst-bkt", BaseKey: "1/2/", FileKey: "files/a.csv"},
		{Kind: ActionKeep, Pkg: &pkg, File: &src, ToBucket: "dst-bkt", BaseKey: "1/2/", FileKey: "files/b.csv"},
		{Kind: ActionDelete, FromBucket: "dst-bkt", BaseKey: "1/2/", FileKey: "files/old.csv"},
	}
	fake := &fakeExecutor{}
	out, err := ExecuteFileActions(context.Background(), fake, actions, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != 3 {
		t.Fatalf("expected 3 results; got %d", len(out))
	}
	if fake.copyCalls != 1 || fake.deleteCalls != 1 {
		t.Errorf("expected 1 copy + 1 delete; got copies=%d deletes=%d", fake.copyCalls, fake.deleteCalls)
	}
	// Locate the executed copy and verify it has version + sha set.
	for _, a := range out {
		if a.Kind == ActionCopy {
			if a.S3VersionID == nil || *a.S3VersionID != "v1" {
				t.Errorf("copy missing version-id; got %v", a.S3VersionID)
			}
			if a.SHA256 == nil || *a.SHA256 != "deadbeef" {
				t.Errorf("copy missing sha256; got %v", a.SHA256)
			}
		}
	}
}

func TestExecuteFileActions_FailFastOnUnrecoverable(t *testing.T) {
	src := SourceFile{S3Bucket: "src-bkt", S3Key: "in/a.csv"}
	pkg := Package{ID: 1, NodeID: "N:p:1", Name: "X"}
	actions := []FileAction{
		{Kind: ActionCopy, Pkg: &pkg, File: &src, ToBucket: "dst-bkt", FileKey: "files/a.csv"},
		{Kind: ActionCopy, Pkg: &pkg, File: &src, ToBucket: "dst-bkt", FileKey: "files/b.csv"},
	}
	fake := &fakeExecutor{
		copyErr: func(int) error { return errors.New("permanent failure") },
	}
	// Use a short retry window via a different approach: we can't easily
	// reduce retryDelay without changing the package, so use a context
	// timeout to bound the test.
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	_, err := ExecuteFileActions(ctx, fake, actions, 2)
	if err == nil {
		t.Fatal("expected error")
	}
}
