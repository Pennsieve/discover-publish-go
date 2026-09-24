package publish

import "github.com/pennsieve/discover-publish-go/internal/extensions"

// PennsieveExtension returns the longest matching Pennsieve extension (with
// leading '.') for the file name, or "" if none.
func PennsieveExtension(fileName string) string { return extensions.PennsieveExtension(fileName) }

// SplitFileName returns the basename and Pennsieve extension parts.
func SplitFileName(fileName string) (string, string) { return extensions.SplitFileName(fileName) }

// HasFullExtension reports whether the file name has a recognized extension.
func HasFullExtension(fileName string) bool { return extensions.HasFullExtension(fileName) }

// LookupFileType returns the FileType for a leading-dot extension. Unknown
// extensions return GenericData.
func LookupFileType(extension string) FileType {
	if tag, ok := extensions.FileTypeMap[extension]; ok {
		return FileType(tag)
	}
	// Lowercase fallback for callers that pass mixed case.
	if tag, ok := extensions.FileTypeMap[lowerString(extension)]; ok {
		return FileType(tag)
	}
	return FileTypeGenericData
}

// CleanS3Key remains in publish since it is workflow-specific.

func lowerString(s string) string {
	out := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		out[i] = c
	}
	return string(out)
}
