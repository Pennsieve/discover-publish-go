package config

import (
	"github.com/pennsieve/discover-publish-go/internal/shared/utils"
)

// S3Config holds the S3-related env-driven settings. Mirrors the
// `s3.*` block in the Scala application.conf.
type S3Config struct {
	Region              string
	AssetBucket         string
	AssetKeyPrefix      string
	CopyChunkSize       int64 // bytes per multipart chunk
	CopyChunkParallelism int  // concurrent UploadPartCopy calls per object
	CopyFileParallelism  int  // concurrent file actions
}

func LoadS3Config() S3Config {
	return S3Config{
		Region:               utils.GetEnvOrDefault("S3_REGION", "us-east-1"),
		AssetBucket:          utils.GetEnvOrDefault("S3_ASSET_BUCKET", ""),
		AssetKeyPrefix:       utils.GetEnvOrDefault("S3_ASSET_KEY_PREFIX", "dataset-assets"),
		CopyChunkSize:        int64(utils.Atoi(utils.GetEnvOrDefault("S3_COPY_CHUNK_SIZE", "4294967296"))),
		CopyChunkParallelism: utils.Atoi(utils.GetEnvOrDefault("S3_COPY_CHUNK_PARALLELISM", "8")),
		CopyFileParallelism:  utils.Atoi(utils.GetEnvOrDefault("S3_COPY_FILE_PARALLELISM", "4")),
	}
}
