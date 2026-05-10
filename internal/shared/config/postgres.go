package config

import (
	"github.com/pennsieve/discover-publish-go/internal/shared/utils"
)

// PostgresDBConfig holds the Postgres connection settings. Mirrors the layout
// used in github-service so deployments can share env conventions.
type PostgresDBConfig struct {
	Host     string
	Port     int
	User     string
	Password *string
	Database string
}

func LoadPostgresDBConfig() PostgresDBConfig {
	pw := utils.GetEnvOrNil("POSTGRES_PASSWORD")
	return PostgresDBConfig{
		Host:     utils.GetEnvOrDefault("POSTGRES_HOST", "localhost"),
		Port:     utils.Atoi(utils.GetEnvOrDefault("POSTGRES_PORT", "5432")),
		User:     utils.GetEnv("POSTGRES_USER"),
		Password: pw,
		Database: utils.GetEnvOrDefault("POSTGRES_DATABASE", "postgres"),
	}
}
