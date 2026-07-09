package frontend

import (
	"net/url"
	"path/filepath"
	"runtime"
	"strings"
)

func parseDroppedPaths(mimeType, payload string) []string {
	lines := strings.FieldsFunc(payload, func(r rune) bool {
		return r == '\n' || r == '\r' || r == 0
	})
	paths := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		lower := strings.ToLower(line)
		if mimeType == "x-special/gnome-copied-files" && (lower == "copy" || lower == "cut") {
			continue
		}
		if strings.EqualFold(mimeType, "text/uri-list") || strings.HasPrefix(line, "file:") {
			if parsed, err := url.Parse(line); err == nil && parsed.Scheme == "file" {
				path := parsed.Path
				if runtime.GOOS == "windows" && strings.HasPrefix(path, "/") && len(path) > 2 && path[2] == ':' {
					path = path[1:]
				}
				if path != "" {
					paths = append(paths, filepath.Clean(path))
				}
				continue
			}
		}
		paths = append(paths, filepath.Clean(strings.TrimPrefix(line, "file://")))
	}
	return paths
}
