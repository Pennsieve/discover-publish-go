// Package postgres provides Postgres connection helpers used by
// discover-publish-go. The pattern mirrors github-service: two strategies
// (RDSProxy for prod with IAM auth, PgDatabase for local with static
// credentials), surfaced through a small DB interface.
package postgres

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/rds/auth"
	"github.com/jackc/pgx/v5"
)

// DB connects to a named database and returns a fresh *pgx.Conn. Callers are
// responsible for closing the connection.
type DB interface {
	Connect(ctx context.Context, databaseName string) (*pgx.Conn, error)
}

// RDSProxy authenticates with an RDS Proxy endpoint using IAM-issued auth
// tokens. Used in production.
type RDSProxy struct {
	awsCfg aws.Config
	host   string
	port   int
	user   string
}

func NewRDSProxy(awsCfg aws.Config, host string, port int, user string) DB {
	return &RDSProxy{awsCfg: awsCfg, host: host, port: port, user: user}
}

func (db *RDSProxy) Connect(ctx context.Context, databaseName string) (*pgx.Conn, error) {
	token, err := auth.BuildAuthToken(
		ctx,
		fmt.Sprintf("%s:%d", db.host, db.port),
		db.awsCfg.Region,
		db.user,
		db.awsCfg.Credentials,
	)
	if err != nil {
		return nil, fmt.Errorf("rds auth token: %w", err)
	}
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s",
		db.host, db.port, db.user, token, databaseName,
	)
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("connect (rds proxy): %w", err)
	}
	return conn, nil
}

// PgDatabase connects with a static username/password. Used for dev/test.
type PgDatabase struct {
	host   string
	port   int
	user   string
	passwd string
}

func NewPgDatabase(host string, port int, user, passwd string) DB {
	return &PgDatabase{host: host, port: port, user: user, passwd: passwd}
}

func (db *PgDatabase) Connect(ctx context.Context, databaseName string) (*pgx.Conn, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s",
		db.host, db.port, db.user, db.passwd, databaseName,
	)
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("connect (static creds): %w", err)
	}
	return conn, nil
}

// SetOrgSearchPath narrows the connection to the organization-scoped schema
// used by pennsieve-api (one schema per organization). All subsequent
// unqualified references to `datasets`, `packages`, etc. resolve there.
func SetOrgSearchPath(ctx context.Context, conn *pgx.Conn, organizationID int) error {
	if _, err := conn.Exec(ctx, fmt.Sprintf(`SET search_path TO %q`, schemaName(organizationID))); err != nil {
		return fmt.Errorf("set search_path: %w", err)
	}
	return nil
}

// schemaName mirrors Organization.schemaId in pennsieve-api: schema names are
// the org id rendered as a decimal string.
func schemaName(orgID int) string {
	return fmt.Sprintf("%d", orgID)
}
