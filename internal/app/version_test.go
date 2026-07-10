package app

import (
	"strings"
	"testing"
)

func TestVersionLineIncludesReleaseMetadata(t *testing.T) {
	line := versionLine()
	for _, value := range []string{Name, Version, Commit, BuildDate} {
		if !strings.Contains(line, value) {
			t.Fatalf("versionLine() = %q, want %q", line, value)
		}
	}
}
