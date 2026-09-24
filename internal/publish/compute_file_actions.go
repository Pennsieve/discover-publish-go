package publish

// ComputeFileActions diffs the previous published manifest against the
// current package files and produces a list of FileActions: copy for new or
// changed files, keep for unchanged files, delete for files that are no
// longer present. Mirrors com.pennsieve.publish.ComputeFileActions.
//
// `bucket` is the publish bucket; `baseKey` is the per-version key prefix
// (the trailing-slash-terminated S3 key under which the dataset's files
// live). Both are stamped onto every emitted action.
func ComputeFileActions(
	previous []FileManifest,
	current []FileManifest,
	currentPackageFiles []PackageFile,
	bucket, baseKey string,
) []FileAction {
	prevByPath := make(map[string]FileManifest, len(previous))
	for _, m := range previous {
		prevByPath[m.Path] = m
	}
	curByPath := make(map[string]FileManifest, len(current))
	for _, m := range current {
		curByPath[m.Path] = m
	}
	pkgFileByKey := make(map[string]PackageFile, len(currentPackageFiles))
	for _, pf := range currentPackageFiles {
		pkgFileByKey[pf.FileKey] = pf
	}

	var actions []FileAction

	// Deletions: paths in previous but not in current.
	for path, prev := range prevByPath {
		if _, stillPresent := curByPath[path]; stillPresent {
			continue
		}
		actions = append(actions, FileAction{
			Kind:        ActionDelete,
			FromBucket:  bucket,
			BaseKey:     baseKey,
			FileKey:     prev.Path,
			S3VersionID: prev.S3VersionID,
		})
	}

	// Copies and keeps for every current path.
	for path, cur := range curByPath {
		pf, ok := pkgFileByKey[path]
		if !ok {
			// Defensive: this shouldn't happen — current FileManifest entries
			// are derived from currentPackageFiles. Skip rather than panic.
			continue
		}
		prev, hadPrev := prevByPath[path]
		switch {
		case !hadPrev:
			// Brand-new path → straight copy.
			actions = append(actions, copyAction(pf, bucket, baseKey, nil))
		case samePackage(cur, prev):
			// Unchanged: keep, preserving the previous s3VersionId in the
			// manifest re-export.
			actions = append(actions, keepAction(pf, bucket, baseKey, prev.S3VersionID))
		default:
			// Path is reused by a different package → overwrite-copy. The
			// previous version-id is recorded on the action so the cleanup
			// lambda can roll back if the publish fails.
			actions = append(actions, copyAction(pf, bucket, baseKey, prev.S3VersionID))
		}
	}

	return actions
}

func samePackage(a, b FileManifest) bool {
	if a.SourcePackageID == nil || b.SourcePackageID == nil {
		return false
	}
	return *a.SourcePackageID == *b.SourcePackageID
}

func copyAction(pf PackageFile, bucket, baseKey string, prevVersionID *string) FileAction {
	return FileAction{
		Kind:        ActionCopy,
		Pkg:         &pf.Package,
		File:        &pf.File,
		ToBucket:    bucket,
		BaseKey:     baseKey,
		FileKey:     pf.FileKey,
		PackageKey:  pf.PackageKey,
		S3VersionID: prevVersionID,
	}
}

func keepAction(pf PackageFile, bucket, baseKey string, prevVersionID *string) FileAction {
	return FileAction{
		Kind:        ActionKeep,
		Pkg:         &pf.Package,
		File:        &pf.File,
		ToBucket:    bucket,
		BaseKey:     baseKey,
		FileKey:     pf.FileKey,
		PackageKey:  pf.PackageKey,
		S3VersionID: prevVersionID,
	}
}
