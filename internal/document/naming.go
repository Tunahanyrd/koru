package document

import (
	"path/filepath"
	"strconv"
	"strings"
)

func DisplayNameCandidate(name string, duplicate int) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "untitled"
	}
	if duplicate <= 0 {
		return name
	}
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	return base + " (" + strconv.Itoa(duplicate) + ")" + ext

}
