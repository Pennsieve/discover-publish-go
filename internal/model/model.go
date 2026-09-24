// Package model holds the row types shared between the store layer and the
// publish workflow layer. Keeping them in a separate package avoids an import
// cycle between internal/store and internal/publish.
package model

// Package is the in-memory representation of a `packages` row.
type Package struct {
	ID     int
	NodeID string
	Name   string
}

// SourceFile is the in-memory representation of a `files` row attached to a
// package. `Name` is the bare basename stored in `files.name`; `FileName` is
// the reconstruction with the right extension (mirrors
// com.pennsieve.models.File.fileName).
type SourceFile struct {
	UUID     string
	Name     string
	FileName string
	Size     int64
	FileType string // store as the raw enum string; publish package wraps in its own type
	S3Bucket string
	S3Key    string
}

// Dataset is the subset of the `datasets` row used by the publish workflow.
type Dataset struct {
	ID          int
	NodeID      string
	Name        string
	Description *string
	Tags        []string
	License     *string
}

// DatasetAsset is the in-memory representation of a `dataset_assets` row.
// The PK is a UUID; we keep it as a string here because nothing in the
// publish workflow inspects it past the row read.
type DatasetAsset struct {
	ID       string
	Name     string
	S3Bucket string
	S3Key    string
}

// PackageWithPath pairs a package with the parent-directory path components.
// Mirrors the Scala `PackagePath = (Package, Seq[String])` type alias.
type PackageWithPath struct {
	Package    Package
	ParentPath []string
}
