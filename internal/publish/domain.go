package publish

import "github.com/pennsieve/discover-publish-go/internal/model"

// Re-export model row types so existing callers within `publish` can keep
// using unqualified names. These are aliases — same underlying type.
type (
	Package          = model.Package
	SourceFile       = model.SourceFile
	Dataset          = model.Dataset
	DatasetAsset     = model.DatasetAsset
	PackageWithPath  = model.PackageWithPath
)

// PackageFile pairs a package + file with the resolved publish-bucket S3
// keys. Mirrors com.pennsieve.publish.PackageFile. This type lives in the
// publish package because its keys are derived by the publish workflow, not
// by the database layer.
type PackageFile struct {
	Package    Package
	File       SourceFile
	PackageKey string
	FileKey    string
}
