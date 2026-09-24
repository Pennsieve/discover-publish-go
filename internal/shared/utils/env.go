package utils

import (
	"fmt"
	"os"
	"strconv"
)

func GetEnv(key string) string {
	return os.Getenv(key)
}

func GetEnvOrDefault(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func GetEnvOrNil(key string) *string {
	if v, ok := os.LookupEnv(key); ok {
		return &v
	}
	return nil
}

func RequireEnv(key string) (string, error) {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return "", fmt.Errorf("missing required env var %q", key)
	}
	return v, nil
}

func RequireEnvInt(key string) (int, error) {
	s, err := RequireEnv(key)
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("env var %q is not a valid int: %w", key, err)
	}
	return n, nil
}

func RequireEnvInt64(key string) (int64, error) {
	s, err := RequireEnv(key)
	if err != nil {
		return 0, err
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("env var %q is not a valid int64: %w", key, err)
	}
	return n, nil
}

func RequireEnvBool(key string) (bool, error) {
	s, err := RequireEnv(key)
	if err != nil {
		return false, err
	}
	b, err := strconv.ParseBool(s)
	if err != nil {
		return false, fmt.Errorf("env var %q is not a valid bool: %w", key, err)
	}
	return b, nil
}

func Atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
