package publish

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestFileManifest_DropsIDInBareEncoding(t *testing.T) {
	id := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	src := "pkg-node"
	m := FileManifest{
		Name:            "data.csv",
		Path:            "files/data.csv",
		Size:            123,
		FileType:        FileTypeCSV,
		SourcePackageID: &src,
		ID:              &id, // should be dropped
	}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), `"id"`) {
		t.Errorf("FileManifest unexpectedly serialized id field: %s", b)
	}
	if !strings.Contains(string(b), `"sourcePackageId":"pkg-node"`) {
		t.Errorf("FileManifest missing sourcePackageId: %s", b)
	}
}

func TestFileManifestWithID_IncludesIDWhenPresent(t *testing.T) {
	id := uuid.MustParse("00000000-0000-0000-0000-000000000002")
	wrapped := FileManifestWithID{
		FileManifest: FileManifest{
			Name:     "x.png",
			Path:     "files/x.png",
			Size:     7,
			FileType: FileTypePNG,
			ID:       &id,
		},
	}
	b, err := json.Marshal(wrapped)
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	if !strings.Contains(got, `"id":"00000000-0000-0000-0000-000000000002"`) {
		t.Errorf("wrapper missing id: %s", got)
	}
	if !strings.Contains(got, `"name":"x.png"`) {
		t.Errorf("wrapper missing name: %s", got)
	}
}

func TestFileManifestWithID_OmitsIDWhenNil(t *testing.T) {
	wrapped := FileManifestWithID{
		FileManifest: FileManifest{
			Name:     "y.md",
			Path:     "files/y.md",
			Size:     1,
			FileType: FileTypeMarkdown,
		},
	}
	b, err := json.Marshal(wrapped)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), `"id"`) {
		t.Errorf("expected id to be omitted when nil: %s", b)
	}
}

func TestPublishedContributor_SnakeCase(t *testing.T) {
	orcid := "0000-0000"
	mi := "Q"
	deg := "Ph.D."
	c := PublishedContributor{
		FirstName:     "Ada",
		LastName:      "Lovelace",
		Orcid:         &orcid,
		MiddleInitial: &mi,
		Degree:        &deg,
	}
	b, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	for _, want := range []string{`"first_name":"Ada"`, `"last_name":"Lovelace"`, `"orcid":"0000-0000"`, `"middle_initial":"Q"`, `"degree":"Ph.D."`} {
		if !strings.Contains(got, want) {
			t.Errorf("contributor JSON missing %q: %s", want, got)
		}
	}
}

func TestPublishedContributor_OmitsNullableFields(t *testing.T) {
	c := PublishedContributor{FirstName: "Ada", LastName: "Lovelace"}
	b, _ := json.Marshal(c)
	got := string(b)
	for _, banned := range []string{`orcid`, `middle_initial`, `degree`} {
		if strings.Contains(got, banned) {
			t.Errorf("expected %q to be omitted: %s", banned, got)
		}
	}
}

func TestDatasetMetadataV5_Defaults(t *testing.T) {
	m := NewDatasetMetadataV5()
	if m.Publisher != "The University of Pennsylvania" {
		t.Errorf("publisher default wrong: %q", m.Publisher)
	}
	if m.Type != "Dataset" {
		t.Errorf("@type default wrong: %q", m.Type)
	}
	if m.PennsieveSchemaVer != "5.0" {
		t.Errorf("schema version default wrong: %q", m.PennsieveSchemaVer)
	}
}

func TestPublishAssetResult_Roundtrip(t *testing.T) {
	id := uuid.MustParse("00000000-0000-0000-0000-000000000003")
	r := PublishAssetResult{
		ExternalIDToPackagePath: PackageExternalIDMap{
			"42":         "files/Brain studies/foo",
			"N:package:1": "files/Brain studies/foo",
		},
		PackageManifests: []FileManifestWithID{{FileManifest: FileManifest{Name: "f.csv", Path: "files/f.csv", Size: 1, FileType: FileTypeCSV, ID: &id}}},
		BannerKey:        "1/banner.jpg",
		BannerManifest:   FileManifestWithID{FileManifest: FileManifest{Name: "banner.jpg", Path: "banner.jpg", Size: 10, FileType: FileTypeJPEG}},
		ReadmeKey:        "1/readme.md",
		ReadmeManifest:   FileManifestWithID{FileManifest: FileManifest{Name: "readme.md", Path: "readme.md", Size: 11, FileType: FileTypeMarkdown}},
		ChangelogKey:     "1/changelog.md",
		ChangelogManifest: FileManifestWithID{FileManifest: FileManifest{Name: "changelog.md", Path: "changelog.md", Size: 12, FileType: FileTypeMarkdown}},
	}
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var rt PublishAssetResult
	if err := json.Unmarshal(b, &rt); err != nil {
		t.Fatalf("roundtrip decode failed: %v\njson: %s", err, b)
	}
	if rt.BannerKey != "1/banner.jpg" {
		t.Errorf("bannerKey lost in roundtrip: %q", rt.BannerKey)
	}
	if got := rt.PackageManifests[0].FileType; got != FileTypeCSV {
		t.Errorf("packageManifests fileType lost: %q", got)
	}
	if rt.PackageManifests[0].ID == nil || rt.PackageManifests[0].ID.String() != id.String() {
		t.Errorf("packageManifests id lost in roundtrip")
	}
}

func TestFileActionList_From(t *testing.T) {
	v := "version-1"
	actions := []FileAction{
		{
			Kind:        ActionCopy,
			ToBucket:    "publish-bucket",
			BaseKey:     "1/2/",
			FileKey:     "files/data.csv",
			S3VersionID: &v,
		},
		{
			Kind:       ActionDelete,
			FromBucket: "publish-bucket",
			BaseKey:    "1/2",
			FileKey:    "files/old.csv",
		},
	}
	list := FileActionListFrom(actions)
	if len(list.FileActionList) != 2 {
		t.Fatalf("expected 2 items; got %d", len(list.FileActionList))
	}
	if list.FileActionList[0].Action != FileActionCopy {
		t.Errorf("action[0] kind wrong: %q", list.FileActionList[0].Action)
	}
	if list.FileActionList[0].Path != "1/2/files/data.csv" {
		t.Errorf("action[0] path wrong: %q", list.FileActionList[0].Path)
	}
	if list.FileActionList[1].Path != "1/2/files/old.csv" {
		t.Errorf("action[1] path wrong: %q", list.FileActionList[1].Path)
	}
}

func TestSortFileManifests(t *testing.T) {
	manifests := []FileManifest{
		{Path: "files/zeta.csv"},
		{Path: "files/Alpha.csv"},
		{Path: "files/beta.csv"},
	}
	SortFileManifests(manifests)
	want := []string{"files/Alpha.csv", "files/beta.csv", "files/zeta.csv"}
	for i, m := range manifests {
		if m.Path != want[i] {
			t.Errorf("sorted[%d]=%q; want %q", i, m.Path, want[i])
		}
	}
}
