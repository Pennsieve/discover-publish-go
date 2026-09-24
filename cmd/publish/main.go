package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/jackc/pgx/v5"

	"github.com/pennsieve/discover-publish-go/internal/publish"
	pgclient "github.com/pennsieve/discover-publish-go/internal/shared/clients/postgres"
	s3client "github.com/pennsieve/discover-publish-go/internal/shared/clients/s3"
	"github.com/pennsieve/discover-publish-go/internal/shared/config"
	"github.com/pennsieve/discover-publish-go/internal/shared/logging"
	"github.com/pennsieve/discover-publish-go/internal/shared/utils"
	"github.com/pennsieve/discover-publish-go/internal/store"
)

func main() {
	logger := logging.New()
	ctx := context.Background()

	start := time.Now()
	logger.Info("discover-publish: starting")

	if err := run(ctx, logger); err != nil {
		logger.Error("publish failed", "error", err)
		os.Exit(1)
	}

	logger.Info("discover-publish: completed",
		"elapsed_seconds", time.Since(start).Round(time.Second).Seconds())
}

func run(ctx context.Context, logger *slog.Logger) error {
	cfg, err := config.LoadJobConfig()
	if err != nil {
		return fmt.Errorf("load env config: %w", err)
	}
	logger.Info("loaded config",
		"action", cfg.PublishAction,
		"dataset_id", cfg.DatasetID,
		"published_dataset_id", cfg.PublishedDatasetID,
		"version", cfg.Version,
		"organization_id", cfg.OrganizationID,
		"workflow_id", cfg.WorkflowID,
		"s3_bucket", cfg.S3Bucket,
		"s3_key", cfg.S3Key,
	)

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(cfg.S3.Region))
	if err != nil {
		return fmt.Errorf("load aws config: %w", err)
	}

	pgConn, err := openPostgres(ctx, awsCfg)
	if err != nil {
		return fmt.Errorf("postgres connect: %w", err)
	}
	defer pgConn.Close(ctx)

	if err := pgclient.SetOrgSearchPath(ctx, pgConn, cfg.OrganizationID); err != nil {
		return err
	}

	s := store.New(pgConn)
	s3 := s3client.NewFromConfig(awsCfg, cfg.S3.CopyChunkSize, cfg.S3.CopyChunkParallelism)

	container, err := publish.NewContainer(ctx, cfg, pgConn, s, s3)
	if err != nil {
		return err
	}

	switch cfg.PublishAction {
	case config.ActionPublishAssets:
		logger.Info("publishing assets")
		return publish.PublishAssets(ctx, container)
	case config.ActionFinalize:
		logger.Info("finalizing publication")
		return publish.Finalize(ctx, container)
	default:
		return fmt.Errorf("unknown publish action: %q", cfg.PublishAction)
	}
}

// openPostgres picks between RDS Proxy (IAM auth) and a static password
// connection based on the ENV variable. Mirrors the github-service convention:
// when ENV is unset or "DOCKER", use a static password; otherwise assume
// production RDS Proxy.
func openPostgres(ctx context.Context, awsCfg aws.Config) (*pgx.Conn, error) {
	pgCfg := config.LoadPostgresDBConfig()

	env := utils.GetEnvOrDefault("ENV", "DOCKER")
	if env == "DOCKER" {
		if pgCfg.Password == nil {
			return nil, fmt.Errorf("POSTGRES_PASSWORD required when ENV=DOCKER")
		}
		db := pgclient.NewPgDatabase(pgCfg.Host, pgCfg.Port, pgCfg.User, *pgCfg.Password)
		return db.Connect(ctx, pgCfg.Database)
	}

	rdsHost := utils.GetEnv("RDS_PROXY_ENDPOINT")
	if rdsHost == "" {
		return nil, fmt.Errorf("RDS_PROXY_ENDPOINT required when ENV=%q", env)
	}
	db := pgclient.NewRDSProxy(awsCfg, rdsHost, pgCfg.Port, pgCfg.User)
	return db.Connect(ctx, pgCfg.Database)
}
