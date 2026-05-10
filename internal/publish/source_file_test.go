package publish

import (
	"testing"

	"github.com/pennsieve/discover-publish-go/internal/model"
)

func TestNewSourceFile_DerivesFileName(t *testing.T) {
	cases := []struct {
		name, s3Key, want string
	}{
		// `name` already has the right extension → unchanged
		{"data.csv", "files/123/data.csv", "data.csv"},
		// `name` lacks the extension → append `.<ext>`
		{"data", "files/123/data.csv", "data.csv"},
		// multi-part Pennsieve extension
		{"slide", "files/abc/slide.ome.tiff", "slide.ome.tiff"},
		// no extension on s3 key → leave name alone
		{"weird", "files/abc/weird", "weird"},
	}
	for _, c := range cases {
		got := model.NewSourceFile("u", c.name, 0, "CSV", "b", c.s3Key)
		if got.FileName != c.want {
			t.Errorf("NewSourceFile(name=%q,s3Key=%q).FileName=%q; want %q",
				c.name, c.s3Key, got.FileName, c.want)
		}
	}
}
