package utils

import "strings"

// JoinKeys joins two S3 keys, ensuring exactly one '/' between them and no
// leading '/'. Mirrors com.pennsieve.publish.utils.joinKeys.
func JoinKeys(prefix, suffix string) string {
	if !strings.HasSuffix(prefix, "/") {
		prefix = prefix + "/"
	}
	suffix = strings.TrimLeft(suffix, "/")
	return strings.TrimLeft(prefix+suffix, "/")
}

// JoinKeysAll folds JoinKeys over a slice of segments.
func JoinKeysAll(parts []string) string {
	out := ""
	for _, p := range parts {
		out = JoinKeys(out, p)
	}
	return out
}
