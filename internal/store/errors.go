package store

import "errors"

var (
	ErrDatasetNotFound      = errors.New("dataset not found")
	ErrDatasetBannerMissing = errors.New("dataset has no banner")
	ErrDatasetReadmeMissing = errors.New("dataset has no readme")
)
