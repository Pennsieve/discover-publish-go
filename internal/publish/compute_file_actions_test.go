package publish

import "testing"

func ptr[T any](v T) *T { return &v }

func sortByKindAndPath(actions []FileAction) {
	// Deterministic order for assertions.
	for i := 0; i < len(actions); i++ {
		for j := i + 1; j < len(actions); j++ {
			if actions[i].Kind > actions[j].Kind ||
				(actions[i].Kind == actions[j].Kind && actions[i].FileKey > actions[j].FileKey) {
				actions[i], actions[j] = actions[j], actions[i]
			}
		}
	}
}

func TestComputeFileActions_AllFourCases(t *testing.T) {
	pkgA := Package{ID: 1, NodeID: "N:p:A", Name: "A"}
	pkgB := Package{ID: 2, NodeID: "N:p:B", Name: "B"}

	previous := []FileManifest{
		// stays unchanged → KeepAction
		{Name: "a.csv", Path: "files/A/a.csv", Size: 1, FileType: FileTypeCSV, SourcePackageID: ptr("N:p:A"), S3VersionID: ptr("v-a-old")},
		// gone in new manifest → DeleteAction
		{Name: "old.csv", Path: "files/old.csv", Size: 1, FileType: FileTypeCSV, SourcePackageID: ptr("N:p:DELETED"), S3VersionID: ptr("v-old")},
		// path reused by a different package → CopyAction with prev versionID
		{Name: "shared.csv", Path: "files/shared.csv", Size: 1, FileType: FileTypeCSV, SourcePackageID: ptr("N:p:A"), S3VersionID: ptr("v-shared-old")},
	}

	current := []FileManifest{
		{Name: "a.csv", Path: "files/A/a.csv", Size: 1, FileType: FileTypeCSV, SourcePackageID: ptr("N:p:A")},
		{Name: "shared.csv", Path: "files/shared.csv", Size: 1, FileType: FileTypeCSV, SourcePackageID: ptr("N:p:B")},
		// brand-new path → CopyAction with no prev versionID
		{Name: "new.csv", Path: "files/new.csv", Size: 1, FileType: FileTypeCSV, SourcePackageID: ptr("N:p:B")},
	}

	pkgFiles := []PackageFile{
		{Package: pkgA, File: SourceFile{Name: "a.csv"}, PackageKey: "files/A", FileKey: "files/A/a.csv"},
		{Package: pkgB, File: SourceFile{Name: "shared.csv"}, PackageKey: "files/shared.csv", FileKey: "files/shared.csv"},
		{Package: pkgB, File: SourceFile{Name: "new.csv"}, PackageKey: "files/new.csv", FileKey: "files/new.csv"},
	}

	actions := ComputeFileActions(previous, current, pkgFiles, "publish-bkt", "1/2/")
	sortByKindAndPath(actions)

	if len(actions) != 4 {
		t.Fatalf("expected 4 actions; got %d: %#v", len(actions), actions)
	}

	// Action ordering after sort: Copy (0), Keep (1), Delete (2). Two copies
	// come first sorted by FileKey.
	if actions[0].Kind != ActionCopy || actions[0].FileKey != "files/new.csv" {
		t.Errorf("actions[0] = %#v; want Copy of files/new.csv", actions[0])
	}
	if actions[0].S3VersionID != nil {
		t.Errorf("new file copy should have nil prev version id; got %v", actions[0].S3VersionID)
	}

	if actions[1].Kind != ActionCopy || actions[1].FileKey != "files/shared.csv" {
		t.Errorf("actions[1] = %#v; want Copy of files/shared.csv", actions[1])
	}
	if actions[1].S3VersionID == nil || *actions[1].S3VersionID != "v-shared-old" {
		t.Errorf("repackaged copy should carry prev version id 'v-shared-old'; got %v", actions[1].S3VersionID)
	}

	if actions[2].Kind != ActionKeep || actions[2].FileKey != "files/A/a.csv" {
		t.Errorf("actions[2] = %#v; want Keep of files/A/a.csv", actions[2])
	}
	if actions[2].S3VersionID == nil || *actions[2].S3VersionID != "v-a-old" {
		t.Errorf("keep should preserve prev version id 'v-a-old'; got %v", actions[2].S3VersionID)
	}

	if actions[3].Kind != ActionDelete || actions[3].FileKey != "files/old.csv" {
		t.Errorf("actions[3] = %#v; want Delete of files/old.csv", actions[3])
	}
}
