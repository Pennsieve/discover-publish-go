// Package test contains shared helpers for integration tests. The body of
// this file is only compiled with the `integration` build tag so it does not
// pull in test dependencies for everyday `go test ./...` runs.

//go:build integration

package test

import (
	"context"
	_ "embed"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/jackc/pgx/v5"
)

//go:embed fixtures/schema.sql
var SchemaSQL string

//go:embed fixtures/seed.sql
var SeedSQL string

// PostgresConn opens a fresh pgx connection to the docker-compose Postgres
// instance. Honors POSTGRES_HOST/PORT/USER/PASSWORD/DATABASE if set;
// defaults match docker-compose.test.yml.
func PostgresConn(ctx context.Context, t *testing.T) *pgx.Conn {
	t.Helper()
	host := envOr("POSTGRES_HOST", "localhost")
	port := envOr("POSTGRES_PORT", "5433")
	user := envOr("POSTGRES_USER", "postgres")
	pw := envOr("POSTGRES_PASSWORD", "password")
	db := envOr("POSTGRES_DATABASE", "postgres")
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, pw, db)

	conn, err := waitFor(ctx, 30*time.Second, func() (*pgx.Conn, error) {
		c, err := pgx.Connect(ctx, dsn)
		if err != nil {
			return nil, err
		}
		if err := c.Ping(ctx); err != nil {
			c.Close(ctx)
			return nil, err
		}
		return c, nil
	})
	if err != nil {
		t.Fatalf("postgres not ready: %v", err)
	}
	return conn
}

// ApplySchemaAndSeed (re)applies schema.sql + seed.sql against a fresh
// connection. Drops the test schema first so re-runs are clean.
func ApplySchemaAndSeed(ctx context.Context, t *testing.T, conn *pgx.Conn) {
	t.Helper()
	if _, err := conn.Exec(ctx, `DROP SCHEMA IF EXISTS "1" CASCADE`); err != nil {
		t.Fatalf("drop schema: %v", err)
	}
	if _, err := conn.Exec(ctx, SchemaSQL); err != nil {
		t.Fatalf("apply schema: %v", err)
	}
	if _, err := conn.Exec(ctx, SeedSQL); err != nil {
		t.Fatalf("apply seed: %v", err)
	}
}

// LocalS3 returns an S3 client pointed at the docker-compose MinIO instance,
// with path-style addressing and the MinIO root credentials. MinIO is an
// S3-compatible OSS server; we use it instead of LocalStack which now
// gates S3 behind a paid license.
func LocalS3(ctx context.Context, t *testing.T) *awss3.Client {
	t.Helper()
	endpoint := envOr("S3_ENDPOINT", "http://localhost:9000")
	accessKey := envOr("S3_ACCESS_KEY", "test")
	secretKey := envOr("S3_SECRET_KEY", "testtest")

	if err := waitURL(ctx, endpoint+"/minio/health/live", 30*time.Second); err != nil {
		t.Fatalf("minio not ready: %v", err)
	}

	cfg, err := awsconfig.LoadDefaultConfig(ctx,
		awsconfig.WithRegion("us-east-1"),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKey, secretKey, "")),
	)
	if err != nil {
		t.Fatalf("load aws config: %v", err)
	}
	return awss3.NewFromConfig(cfg, func(o *awss3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
		o.UsePathStyle = true
	})
}

// LocalstackS3 is the legacy alias kept for backward compatibility; some
// callers may still reference it. Delegates to LocalS3.
func LocalstackS3(ctx context.Context, t *testing.T) *awss3.Client { return LocalS3(ctx, t) }

// CreateBucket creates a bucket and enables versioning. Idempotent.
func CreateBucket(ctx context.Context, t *testing.T, c *awss3.Client, name string) {
	t.Helper()
	_, err := c.CreateBucket(ctx, &awss3.CreateBucketInput{Bucket: &name})
	if err != nil && !isAlreadyExistsErr(err) {
		t.Fatalf("create bucket %s: %v", name, err)
	}
	// Versioning is required for the publish bucket so manifest writes
	// return a VersionId. Enable on every bucket to keep tests simple.
	if _, err := c.PutBucketVersioning(ctx, &awss3.PutBucketVersioningInput{
		Bucket: &name,
		VersioningConfiguration: &s3types.VersioningConfiguration{
			Status: s3types.BucketVersioningStatusEnabled,
		},
	}); err != nil {
		t.Fatalf("enable versioning %s: %v", name, err)
	}
}

func envOr(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func waitFor[T any](ctx context.Context, max time.Duration, fn func() (T, error)) (T, error) {
	deadline := time.Now().Add(max)
	var zero T
	var lastErr error
	for time.Now().Before(deadline) {
		v, err := fn()
		if err == nil {
			return v, nil
		}
		lastErr = err
		select {
		case <-ctx.Done():
			return zero, ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("timed out after %s", max)
	}
	return zero, lastErr
}

func waitURL(ctx context.Context, url string, max time.Duration) error {
	_, err := waitFor(ctx, max, func() (struct{}, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return struct{}{}, err
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return struct{}{}, err
		}
		_ = resp.Body.Close()
		if resp.StatusCode >= 500 {
			return struct{}{}, fmt.Errorf("status %d", resp.StatusCode)
		}
		return struct{}{}, nil
	})
	return err
}

func isAlreadyExistsErr(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return contains(msg, "BucketAlreadyOwnedByYou") || contains(msg, "BucketAlreadyExists")
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
