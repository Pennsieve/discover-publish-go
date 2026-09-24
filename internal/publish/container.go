package publish

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	s3client "github.com/pennsieve/discover-publish-go/internal/shared/clients/s3"
	"github.com/pennsieve/discover-publish-go/internal/shared/config"
	"github.com/pennsieve/discover-publish-go/internal/store"
)

// Container is the workflow's bundle of dependencies and per-run state. It
// replaces the Scala PublishContainer.
type Container struct {
	Cfg     *config.JobConfig
	Store   *store.Store
	PgConn  *pgx.Conn // exposed so GetOrCreateChangelog can BeginTx
	S3      *s3client.Client
	Dataset *Dataset

	Contributors         []PublishedContributor
	Collections          []PublishedCollection
	ExternalPublications []PublishedExternalPublication
}

// NewContainer loads the dataset row and parses the JSON-encoded
// CONTRIBUTORS/COLLECTIONS/EXTERNAL_PUBLICATIONS env vars. It does not open
// any S3 sessions or DB connections — those are passed in already-prepared.
func NewContainer(
	ctx context.Context,
	cfg *config.JobConfig,
	pgConn *pgx.Conn,
	s *store.Store,
	s3 *s3client.Client,
) (*Container, error) {
	ds, err := s.GetDataset(ctx, cfg.DatasetID)
	if err != nil {
		return nil, fmt.Errorf("load dataset: %w", err)
	}

	var contribs []PublishedContributor
	if err := json.Unmarshal([]byte(cfg.ContributorsJSON), &contribs); err != nil {
		return nil, fmt.Errorf("parse CONTRIBUTORS: %w", err)
	}
	var colls []PublishedCollection
	if err := json.Unmarshal([]byte(cfg.CollectionsJSON), &colls); err != nil {
		return nil, fmt.Errorf("parse COLLECTIONS: %w", err)
	}
	var extPubs []PublishedExternalPublication
	if err := json.Unmarshal([]byte(cfg.ExternalPublicationsJSON), &extPubs); err != nil {
		return nil, fmt.Errorf("parse EXTERNAL_PUBLICATIONS: %w", err)
	}

	return &Container{
		Cfg:                  cfg,
		Store:                s,
		PgConn:               pgConn,
		S3:                   s3,
		Dataset:              ds,
		Contributors:         contribs,
		Collections:          colls,
		ExternalPublications: extPubs,
	}, nil
}
