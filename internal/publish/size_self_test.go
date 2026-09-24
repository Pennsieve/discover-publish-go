package publish

import "testing"

func TestSizeCountingOwnSize(t *testing.T) {
	// Direct from Scala behavior: writing the size as part of the document
	// adds digits, which may itself bump the document over a digit boundary.
	cases := map[int]int{
		0:     1, // "0" + 1 digit width = 1
		8:     9,
		95:    97, // 95 + 2 digits = 97 (still 2 digits)
		997:   1001,   // 997 + 3 = 1000 → 4 digits → +1 → 1001
		99996: 100002, // 99996 + 5 = 100001 → 6 digits → +1 → 100002
	}
	for in, want := range cases {
		got := SizeCountingOwnSize(in)
		if got != want {
			t.Errorf("SizeCountingOwnSize(%d)=%d; want %d", in, got, want)
		}
	}
}
