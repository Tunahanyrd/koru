package search

import "testing"

func TestBuildMatchQuery(t *testing.T) {
	tests := []struct {
		name  string
		query string
		want  string
	}{
		{
			name:  "empty",
			query: "",
			want:  "",
		},
		{
			name:  "whitespace only",
			query: "   \t\n  ",
			want:  "",
		},
		{
			name:  "single term",
			query: "invoice",
			want:  `"invoice"`,
		},
		{
			name:  "multiple terms",
			query: "tax receipt",
			want:  `"tax" "receipt"`,
		},
		{
			name:  "extra whitespace",
			query: "  tax   receipt  ",
			want:  `"tax" "receipt"`,
		},
		{
			name:  "quoted input is treated as text",
			query: `"tax"`,
			want:  `"""tax"""`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildMatchQuery(tt.query)
			if got != tt.want {
				t.Fatalf("BuildMatchQuery(%q) = %q, want %q", tt.query, got, tt.want)
			}
		})
	}
}

func TestNormalizeLimit(t *testing.T) {
	tests := []struct {
		name  string
		limit int
		want  int
	}{
		{
			name:  "zero uses default",
			limit: 0,
			want:  DefaultLimit,
		},
		{
			name:  "negative uses default",
			limit: -10,
			want:  DefaultLimit,
		},
		{
			name:  "positive is kept",
			limit: 7,
			want:  7,
		},
		{
			name:  "too large is capped",
			limit: MaxLimit + 1,
			want:  MaxLimit,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NormalizeLimit(tt.limit)
			if got != tt.want {
				t.Fatalf("NormalizeLimit(%d) = %d, want %d", tt.limit, got, tt.want)
			}
		})
	}
}
