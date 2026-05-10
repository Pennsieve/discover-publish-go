package config

import (
	"fmt"
	"strings"

	"github.com/pennsieve/discover-publish-go/internal/shared/utils"
)

// PublishAction is the requested step. Mirrors the Scala
// `PUBLISH_ACTION` env var: "publish-assets" or "finalize".
type PublishAction string

const (
	ActionPublishAssets PublishAction = "publish-assets"
	ActionFinalize      PublishAction = "finalize"
)

func parsePublishAction(s string) (PublishAction, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case string(ActionPublishAssets):
		return ActionPublishAssets, nil
	case string(ActionFinalize):
		return ActionFinalize, nil
	default:
		return "", fmt.Errorf("invalid PUBLISH_ACTION %q", s)
	}
}

// JobConfig captures all per-run inputs read from environment variables.
// Matches Main.scala's env-var contract.
type JobConfig struct {
	PublishAction PublishAction
	WorkflowID    int64
	ExpectPrev    bool

	UserID        int
	UserFirstName string
	UserLastName  string
	UserOrcid     string
	UserNodeID    string

	OrganizationID     int
	OrganizationNodeID string
	OrganizationName   string

	DatasetID          int
	DatasetNodeID      string
	PublishedDatasetID int
	Version            int

	// Raw JSON strings; parsed in the publish layer when we know the schema.
	ContributorsJSON          string
	CollectionsJSON           string
	ExternalPublicationsJSON  string

	DOI string

	S3Bucket    string
	S3Key       string // always normalized to end with '/'

	S3 S3Config
}

// LoadJobConfig reads the per-run env-var matrix.
func LoadJobConfig() (*JobConfig, error) {
	action, err := requireAction("PUBLISH_ACTION")
	if err != nil {
		return nil, err
	}

	workflowID, err := utils.RequireEnvInt64("WORKFLOW_ID")
	if err != nil {
		return nil, err
	}
	if workflowID != 5 {
		return nil, fmt.Errorf("only WORKFLOW_ID=5 is supported, got %d", workflowID)
	}

	expectPrev, err := utils.RequireEnvBool("EXPECT_PREVIOUS")
	if err != nil {
		return nil, err
	}

	userID, err := utils.RequireEnvInt("USER_ID")
	if err != nil {
		return nil, err
	}
	userFirstName, err := utils.RequireEnv("USER_FIRST_NAME")
	if err != nil {
		return nil, err
	}
	userLastName, err := utils.RequireEnv("USER_LAST_NAME")
	if err != nil {
		return nil, err
	}
	userOrcid, err := utils.RequireEnv("USER_ORCID")
	if err != nil {
		return nil, err
	}
	userNodeID, err := utils.RequireEnv("USER_NODE_ID")
	if err != nil {
		return nil, err
	}

	orgID, err := utils.RequireEnvInt("ORGANIZATION_ID")
	if err != nil {
		return nil, err
	}
	orgNodeID, err := utils.RequireEnv("ORGANIZATION_NODE_ID")
	if err != nil {
		return nil, err
	}
	orgName, err := utils.RequireEnv("ORGANIZATION_NAME")
	if err != nil {
		return nil, err
	}

	datasetID, err := utils.RequireEnvInt("DATASET_ID")
	if err != nil {
		return nil, err
	}
	datasetNodeID, err := utils.RequireEnv("DATASET_NODE_ID")
	if err != nil {
		return nil, err
	}
	publishedDatasetID, err := utils.RequireEnvInt("PUBLISHED_DATASET_ID")
	if err != nil {
		return nil, err
	}
	version, err := utils.RequireEnvInt("VERSION")
	if err != nil {
		return nil, err
	}

	contributors, err := utils.RequireEnv("CONTRIBUTORS")
	if err != nil {
		return nil, err
	}
	collections, err := utils.RequireEnv("COLLECTIONS")
	if err != nil {
		return nil, err
	}
	externalPubs, err := utils.RequireEnv("EXTERNAL_PUBLICATIONS")
	if err != nil {
		return nil, err
	}
	doi, err := utils.RequireEnv("DOI")
	if err != nil {
		return nil, err
	}

	s3Bucket, err := utils.RequireEnv("S3_BUCKET")
	if err != nil {
		return nil, err
	}
	s3Key, err := utils.RequireEnv("S3_PUBLISH_KEY")
	if err != nil {
		return nil, err
	}
	if !strings.HasSuffix(s3Key, "/") {
		s3Key = s3Key + "/"
	}

	s3Cfg := LoadS3Config()

	return &JobConfig{
		PublishAction:            action,
		WorkflowID:               workflowID,
		ExpectPrev:               expectPrev,
		UserID:                   userID,
		UserFirstName:            userFirstName,
		UserLastName:             userLastName,
		UserOrcid:                userOrcid,
		UserNodeID:               userNodeID,
		OrganizationID:           orgID,
		OrganizationNodeID:       orgNodeID,
		OrganizationName:         orgName,
		DatasetID:                datasetID,
		DatasetNodeID:            datasetNodeID,
		PublishedDatasetID:       publishedDatasetID,
		Version:                  version,
		ContributorsJSON:         contributors,
		CollectionsJSON:          collections,
		ExternalPublicationsJSON: externalPubs,
		DOI:                      doi,
		S3Bucket:                 s3Bucket,
		S3Key:                    s3Key,
		S3:                       s3Cfg,
	}, nil
}

func requireAction(key string) (PublishAction, error) {
	s, err := utils.RequireEnv(key)
	if err != nil {
		return "", err
	}
	return parsePublishAction(s)
}
