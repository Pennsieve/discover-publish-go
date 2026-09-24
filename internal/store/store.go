// Package store wraps the read paths into the organization-scoped Postgres
// schema that the publish workflow needs: datasets, packages, files,
// dataset_ignore_files, and dataset_assets.
//
// Connections are passed in from the caller; this package does not own the
// connection lifecycle. Each method is independent and runs as a single
// statement (no transactions are required by the publish workflow itself).
//
// Identifiers are unqualified (e.g. `datasets`, `packages`); the caller must
// have set search_path to the organization schema with
// postgres.SetOrgSearchPath beforehand.
package store

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Conn is the subset of *pgx.Conn that the store uses. Defining it as an
// interface lets tests substitute a mock or pooled wrapper.
type Conn interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// Store provides read methods against the org-scoped Postgres schema. The
// store does not perform any transactional writes; the only mutation it
// exposes is GetOrCreateChangelog (mirrors the Scala behavior of
// auto-provisioning a default changelog asset).
type Store struct {
	conn Conn
}

func New(conn Conn) *Store {
	return &Store{conn: conn}
}
