package publish

import (
	"context"
	"path"

	"github.com/pennsieve/discover-publish-go/internal/shared/utils"
	"github.com/pennsieve/discover-publish-go/internal/store"
)

// BuildPackageFiles fans out every package's source files and produces one
// PackageFile per source file with the publish-bucket S3 keys resolved.
// Single-source packages are flattened: the file is placed directly under
// the parent path with the package name (and the source file's extension if
// the package name doesn't already carry one). Multi-source packages
// produce a sub-directory keyed by the package name.
//
// Files whose basename matches an entry in dataset_ignore_files are
// dropped. Mirrors com.pennsieve.publish.BuildPackageFiles.
func BuildPackageFiles(
	ctx context.Context,
	s *store.Store,
	ignoreFiles []string,
	pkgs []PackageWithPath,
) ([]PackageFile, error) {
	ignore := make(map[string]struct{}, len(ignoreFiles))
	for _, f := range ignoreFiles {
		ignore[f] = struct{}{}
	}

	var out []PackageFile
	for _, pp := range pkgs {
		files, err := s.GetSourceFiles(ctx, pp.Package.ID)
		if err != nil {
			return nil, err
		}
		generated := generatePackageFile(pp.Package, pp.ParentPath, files)
		for _, pf := range generated {
			if _, drop := ignore[path.Base(pf.FileKey)]; drop {
				continue
			}
			out = append(out, pf)
		}
	}
	return out, nil
}

// generatePackageFile is a pure helper that resolves the package-key and
// file-key for each source file in a package. Mirrors
// BuildPackageFiles.generatePackageFile.
func generatePackageFile(pkg Package, parentPath []string, files []SourceFile) []PackageFile {
	const fileDirectory = "files"

	// Three cases (only two relevant here; collections produce no files):
	//   1) single source → file takes the package name + source's extension
	//      and sits directly under parentPath
	//   2) many sources → each source keeps its own filename inside a
	//      directory named after the package
	if len(files) == 1 {
		f := files[0]
		_, extension := SplitFileName(f.FileName)
		nameWithExt := pkg.Name
		if !HasFullExtension(pkg.Name) {
			nameWithExt = pkg.Name + extension
		}

		segments := append([]string{fileDirectory}, parentPath...)
		segments = append(segments, nameWithExt)
		for i, s := range segments {
			segments[i] = CleanS3Key(s)
		}
		packageKey := utils.JoinKeysAll(segments)
		return []PackageFile{{
			Package:    pkg,
			File:       f,
			PackageKey: packageKey,
			FileKey:    packageKey,
		}}
	}

	out := make([]PackageFile, 0, len(files))
	dirSegments := append([]string{fileDirectory}, parentPath...)
	dirSegments = append(dirSegments, pkg.Name)
	for i, s := range dirSegments {
		dirSegments[i] = CleanS3Key(s)
	}
	packageKey := utils.JoinKeysAll(dirSegments)

	for _, f := range files {
		fileKey := utils.JoinKeys(packageKey, CleanS3Key(f.FileName))
		out = append(out, PackageFile{
			Package:    pkg,
			File:       f,
			PackageKey: packageKey,
			FileKey:    fileKey,
		})
	}
	return out
}
