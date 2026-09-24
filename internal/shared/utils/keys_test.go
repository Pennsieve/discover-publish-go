package utils

import "testing"

func TestJoinKeys(t *testing.T) {
	cases := []struct {
		prefix, suffix, want string
	}{
		{"a", "b", "a/b"},
		{"a/", "b", "a/b"},
		{"a/", "/b", "a/b"},
		{"a", "/b", "a/b"},
		{"", "b", "b"},
		{"a", "", "a/"},
	}
	for _, c := range cases {
		got := JoinKeys(c.prefix, c.suffix)
		if got != c.want {
			t.Errorf("JoinKeys(%q,%q)=%q; want %q", c.prefix, c.suffix, got, c.want)
		}
	}
}

func TestJoinKeysAll(t *testing.T) {
	got := JoinKeysAll([]string{"files", "Brain studies", "2018", "Brain 01"})
	want := "files/Brain studies/2018/Brain 01"
	if got != want {
		t.Errorf("got %q; want %q", got, want)
	}
}
