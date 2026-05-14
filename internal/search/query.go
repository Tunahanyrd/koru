package search

import "strings"

func NormalizeLimit(limit int) int {
	if limit <= 0 {
		return DefaultLimit
	}
	if limit > MaxLimit {
		return MaxLimit
	}
	return limit
}

// BuildMatchQuery converts plain user search text into a safe SQLite FTS5
// MATCH query.
//
// Koru's search box is meant to accept normal text, not raw FTS syntax.
// Each whitespace-separated term is quoted before being joined back together,
// so characters that have meaning in FTS5 do not accidentally change the query.
//
// Empty or whitespace-only input returns an empty string. Callers treat that as
// a valid empty search, not an error.
func BuildMatchQuery(query string) string {
	terms := strings.Fields(query)
	if len(terms) == 0 {
		return ""
	}

	quoted := make([]string, 0, len(terms))
	for _, term := range terms {
		term = strings.TrimSpace(term)
		if term == "" {
			continue
		}
		quoted = append(quoted, quoteTerm(term))
	}

	return strings.Join(quoted, " ")
}

func quoteTerm(term string) string {
	return `"` + strings.ReplaceAll(term, `"`, `""`) + `"`
}
