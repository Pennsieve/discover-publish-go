package s3

import (
	"strconv"
	"strings"
	"testing"
)

func TestBuildPartRanges_ExactMultiple(t *testing.T) {
	got := buildPartRanges(30, 10)
	want := []string{"bytes=0-9", "bytes=10-19", "bytes=20-29"}
	if !equal(got, want) {
		t.Errorf("got %v; want %v", got, want)
	}
}

func TestBuildPartRanges_LastPartTruncated(t *testing.T) {
	got := buildPartRanges(25, 10)
	want := []string{"bytes=0-9", "bytes=10-19", "bytes=20-24"}
	if !equal(got, want) {
		t.Errorf("got %v; want %v", got, want)
	}
}

func TestBuildPartRanges_Single(t *testing.T) {
	got := buildPartRanges(10, 100)
	want := []string{"bytes=0-9"}
	if !equal(got, want) {
		t.Errorf("got %v; want %v", got, want)
	}
}

func TestBuildPartRanges_Contiguous(t *testing.T) {
	const objectSize int64 = 5*1024*1024*1024 + 7 // just over 5 GiB
	const partSize int64 = 4*1024*1024*1024 - 1   // just under 4 GiB
	parts := buildPartRanges(objectSize, partSize)

	// Walk the ranges and verify they cover [0, objectSize) without gap or
	// overlap.
	var prevEnd int64 = -1
	for i, p := range parts {
		from, to, err := parseRange(p)
		if err != nil {
			t.Fatalf("parse %q: %v", p, err)
		}
		if i == 0 && from != 0 {
			t.Fatalf("first range starts at %d; want 0", from)
		}
		if from != prevEnd+1 {
			t.Fatalf("range %d starts at %d; want %d (gap or overlap)", i, from, prevEnd+1)
		}
		if to < from {
			t.Fatalf("range %d ends before it starts: %d-%d", i, from, to)
		}
		prevEnd = to
	}
	if prevEnd != objectSize-1 {
		t.Fatalf("last range ends at %d; want %d", prevEnd, objectSize-1)
	}
}

func TestBuildPartRanges_ZeroOrNegative(t *testing.T) {
	if got := buildPartRanges(0, 100); len(got) != 0 {
		t.Errorf("expected empty for 0-byte object; got %v", got)
	}
	if got := buildPartRanges(100, 0); len(got) != 0 {
		t.Errorf("expected empty for 0-size part; got %v", got)
	}
}

func TestEncodeCopySource(t *testing.T) {
	if got := encodeCopySource("a", "b/c", nil); got != "a/b/c" {
		t.Errorf("no version id: got %q", got)
	}
	v := "ver-1"
	if got := encodeCopySource("a", "b/c", &v); got != "a/b/c?versionId=ver-1" {
		t.Errorf("with version id: got %q", got)
	}
	empty := ""
	if got := encodeCopySource("a", "b/c", &empty); got != "a/b/c" {
		t.Errorf("empty version id should be elided: got %q", got)
	}
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func parseRange(s string) (int64, int64, error) {
	if !strings.HasPrefix(s, "bytes=") {
		return 0, 0, &parseError{s, "missing bytes= prefix"}
	}
	body := strings.TrimPrefix(s, "bytes=")
	parts := strings.Split(body, "-")
	if len(parts) != 2 {
		return 0, 0, &parseError{s, "expected one '-'"}
	}
	from, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, 0, err
	}
	to, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return 0, 0, err
	}
	return from, to, nil
}

type parseError struct {
	input string
	msg   string
}

func (e *parseError) Error() string { return e.msg + ": " + e.input }
