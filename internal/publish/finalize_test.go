package publish

import (
	"testing"
)

func TestWriteManifest_SelfSize(t *testing.T) {
	// Verify the self-size invariant: when we set the manifest entry's
	// `size` to the value computed by SizeCountingOwnSize, the resulting
	// JSON document must be exactly that many bytes.
	dataset := &Dataset{ID: 1, Name: "Test"}
	manifests := []FileManifest{
		{Name: "a.csv", Path: "files/a.csv", Size: 100, FileType: FileTypeCSV, SourcePackageID: ptr("N:p:A")},
		{Name: "banner.jpg", Path: "banner.jpg", Size: 50, FileType: FileTypeJPEG},
	}

	selfSize := computeSelfSizeFor(t, dataset, manifests)
	final := buildManifestFor(dataset, manifests, int64(selfSize))
	payload, err := jsonMarshalDropNulls(final)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if got := int64(len(payload)); got != int64(selfSize) {
		t.Fatalf("self-size invariant broken: encoded payload length=%d, claimed size=%d",
			got, selfSize)
	}
}

func TestFilterPackageAttached(t *testing.T) {
	in := []FileManifest{
		{Path: "a", SourcePackageID: ptr("N:p:1")},
		{Path: "b", SourcePackageID: nil},
		{Path: "c", SourcePackageID: ptr("")},
		{Path: "d", SourcePackageID: ptr("N:p:2")},
	}
	got := filterPackageAttached(in)
	if len(got) != 2 {
		t.Fatalf("expected 2 surviving manifests; got %d", len(got))
	}
	if got[0].Path != "a" || got[1].Path != "d" {
		t.Errorf("filter dropped wrong entries: %#v", got)
	}
}

// computeSelfSizeFor and buildManifestFor mirror what writeManifest does
// without performing the upload.
func computeSelfSizeFor(t *testing.T, dataset *Dataset, manifests []FileManifest) int {
	t.Helper()
	unsized := buildManifestFor(dataset, manifests, 0)
	payload, err := jsonMarshalDropNulls(unsized)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return SizeCountingOwnSize(len(payload) - 1)
}

func buildManifestFor(dataset *Dataset, manifests []FileManifest, selfSize int64) DatasetMetadataV5 {
	selfEntry := FileManifest{
		Name:     ManifestFilename,
		Path:     ManifestFilename,
		Size:     selfSize,
		FileType: FileTypeJSON,
	}
	entries := append([]FileManifest{selfEntry}, manifests...)
	SortFileManifests(entries)

	m := NewDatasetMetadataV5()
	m.Name = dataset.Name
	orcid := ""
	m.Creator = PublishedContributor{Orcid: &orcid}
	m.Keywords = dataset.Tags
	m.DatePublished = "2026-01-01"
	m.License = dataset.License
	m.ID = DOIURL("10.0/test")
	m.Files = entries
	return m
}
