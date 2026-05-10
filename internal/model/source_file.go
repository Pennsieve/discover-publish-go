package model

import (
	"strings"

	"github.com/pennsieve/discover-publish-go/internal/extensions"
)

// NewSourceFile builds a SourceFile and computes FileName the same way the
// Scala File.fileName accessor does: take the recognized extension off the
// s3Key (without its leading '.'), and if `name` does not already end with
// the dotted form, append `.<ext>`.
func NewSourceFile(uuid, name string, size int64, fileType, s3Bucket, s3Key string) SourceFile {
	ext := extensions.GetFullExtension(s3Key)
	fileName := name
	if ext != "" && !strings.HasSuffix(name, ext) {
		fileName = name + "." + ext
	}
	return SourceFile{
		UUID:     uuid,
		Name:     name,
		FileName: fileName,
		Size:     size,
		FileType: fileType,
		S3Bucket: s3Bucket,
		S3Key:    s3Key,
	}
}
