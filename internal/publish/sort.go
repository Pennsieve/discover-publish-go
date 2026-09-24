package publish

import (
	"sort"
	"strings"
)

// sortByPath stably sorts manifests in case-insensitive path order, with a
// tiebreak on the case-sensitive comparison. Mirrors
// org.apache.commons.io.comparator.NameFileComparator used in the Scala
// FileManifest Ordered impl, which compares file system paths
// case-insensitively (default).
func sortByPath(in []FileManifest) {
	sort.SliceStable(in, func(i, j int) bool {
		ai, aj := in[i].Path, in[j].Path
		ci := strings.ToLower(ai)
		cj := strings.ToLower(aj)
		if ci != cj {
			return ci < cj
		}
		return ai < aj
	})
}
