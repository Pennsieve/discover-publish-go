package publish

import "testing"

func TestPennsieveExtension_LongestMatchWins(t *testing.T) {
	cases := map[string]string{
		"data.csv":          ".csv",
		"image.OME.TIFF":    ".ome.tiff",
		"foo.tar.gz":        ".tar.gz",
		"unknown":           "",
		"Dockerfile":        "Dockerfile",
		"path/to/data.json": ".json",
	}
	for name, want := range cases {
		got := PennsieveExtension(name)
		if got != want {
			t.Errorf("PennsieveExtension(%q)=%q; want %q", name, got, want)
		}
	}
}

func TestSplitFileName(t *testing.T) {
	cases := []struct {
		in        string
		base, ext string
	}{
		{"banner.jpg", "banner", ".jpg"},
		{"slide.OME.tiff", "slide", ".ome.tiff"},
		{"path/to/foo.csv", "foo", ".csv"},
		{"weird", "weird", ""},
	}
	for _, c := range cases {
		gotBase, gotExt := SplitFileName(c.in)
		if gotBase != c.base || gotExt != c.ext {
			t.Errorf("SplitFileName(%q)=(%q,%q); want (%q,%q)", c.in, gotBase, gotExt, c.base, c.ext)
		}
	}
}

func TestLookupFileType(t *testing.T) {
	cases := map[string]FileType{
		".jpg":  FileTypeJPEG,
		".jpeg": FileTypeJPEG,
		".md":   FileTypeMarkdown,
		".png":  FileTypePNG,
		".unknown": FileTypeGenericData,
	}
	for ext, want := range cases {
		got := LookupFileType(ext)
		if got != want {
			t.Errorf("LookupFileType(%q)=%q; want %q", ext, got, want)
		}
	}
}

func TestCleanS3Key(t *testing.T) {
	cases := map[string]string{
		"hello":          "hello",
		"my file.csv":    "my_file.csv",
		"weird/path":     "weird_path",
		"unicode-π!":     "unicode-π!",
		"...":            "...", // multiple dots stay (each is allowed)
		".":              "%2E",
		"..":             "%2E%2E",
	}
	for in, want := range cases {
		got := CleanS3Key(in)
		if got != want {
			t.Errorf("CleanS3Key(%q)=%q; want %q", in, got, want)
		}
	}
}
