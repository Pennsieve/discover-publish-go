package publish

import (
	"testing"

	"github.com/pennsieve/discover-publish-go/internal/model"
)

func TestGeneratePackageFile_SingleFileFlatten(t *testing.T) {
	pkg := Package{ID: 1, NodeID: "N:package:1", Name: "Brain Scan"}
	parent := []string{"Studies", "2018"}
	files := []SourceFile{model.NewSourceFile("u", "scan", 1024, string(FileTypeJPEG), "src", "ds/scan.jpg")}

	got := generatePackageFile(pkg, parent, files)
	if len(got) != 1 {
		t.Fatalf("expected 1 PackageFile; got %d", len(got))
	}
	want := "files/Studies/2018/Brain_Scan.jpg"
	if got[0].PackageKey != want {
		t.Errorf("packageKey=%q; want %q", got[0].PackageKey, want)
	}
	if got[0].FileKey != want {
		t.Errorf("fileKey=%q; want %q", got[0].FileKey, want)
	}
}

func TestGeneratePackageFile_PackageNameAlreadyHasExtension(t *testing.T) {
	// If pkg.name already has an extension, no extension is appended; the
	// Scala code uses ' '.trim to produce empty append.
	pkg := Package{ID: 1, NodeID: "N:package:1", Name: "data.csv"}
	files := []SourceFile{model.NewSourceFile("u", "data", 0, string(FileTypeCSV), "src", "ds/data.csv")}

	got := generatePackageFile(pkg, nil, files)
	if len(got) != 1 || got[0].PackageKey != "files/data.csv" {
		t.Errorf("unexpected packageKey; got %#v", got)
	}
}

func TestGeneratePackageFile_MultiFileDirectory(t *testing.T) {
	pkg := Package{ID: 2, NodeID: "N:package:2", Name: "Imaging"}
	parent := []string{"Studies"}
	files := []SourceFile{
		model.NewSourceFile("u1", "a", 1, string(FileTypePNG), "src", "ds/a.png"),
		model.NewSourceFile("u2", "b with space", 1, string(FileTypePNG), "src", "ds/b with space.png"),
	}
	got := generatePackageFile(pkg, parent, files)
	if len(got) != 2 {
		t.Fatalf("expected 2 PackageFiles; got %d", len(got))
	}
	if got[0].PackageKey != "files/Studies/Imaging" {
		t.Errorf("packageKey[0]=%q", got[0].PackageKey)
	}
	if got[0].FileKey != "files/Studies/Imaging/a.png" {
		t.Errorf("fileKey[0]=%q", got[0].FileKey)
	}
	if got[1].FileKey != "files/Studies/Imaging/b_with_space.png" {
		t.Errorf("fileKey[1]=%q", got[1].FileKey)
	}
}

func TestGeneratePackageFile_NoSourcesProducesNothing(t *testing.T) {
	pkg := Package{ID: 3, NodeID: "N:collection:3", Name: "Folder"}
	got := generatePackageFile(pkg, nil, nil)
	if len(got) != 0 {
		t.Errorf("expected empty for collections; got %v", got)
	}
}
