package frontend

import "testing"

func TestParseDroppedPaths(t *testing.T) {
	got := parseDroppedPaths("text/uri-list", "# comment\nfile:///tmp/a%20b.txt\nfile:///home/user/c.txt\n")
	want := []string{"/tmp/a b.txt", "/home/user/c.txt"}
	if len(got) != len(want) {
		t.Fatalf("paths = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("path %d = %q, want %q", i, got[i], want[i])
		}
	}

	got = parseDroppedPaths("text/plain", "/tmp/a.txt\n/tmp/b.txt")
	if len(got) != 2 || got[0] != "/tmp/a.txt" || got[1] != "/tmp/b.txt" {
		t.Fatalf("plain paths = %+v", got)
	}

	got = parseDroppedPaths("x-special/gnome-copied-files", "copy\nfile:///tmp/a.txt\nfile:///tmp/b.txt\n")
	if len(got) != 2 || got[0] != "/tmp/a.txt" || got[1] != "/tmp/b.txt" {
		t.Fatalf("gnome copied paths = %+v", got)
	}
}
