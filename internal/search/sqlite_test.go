package search_test

import (
	"context"
	"koru/internal/search"
	"koru/internal/store"
	"testing"
)

func TestNormalizeLimit(t *testing.T) {
	tests := []struct {
		name  string
		limit int
		want  int
	}{
		{name: "default for zero", limit: 0, want: search.DefaultLimit},
		{name: "default for negative", limit: -1, want: search.DefaultLimit},
		{name: "keeps valid limit", limit: 10, want: 10},
		{name: "caps large limit", limit: search.MaxLimit + 1, want: search.MaxLimit},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := search.NormalizeLimit(tt.limit); got != tt.want {
				t.Fatalf("NormalizeLimit(%d) = %d, want %d", tt.limit, got, tt.want)
			}
		})
	}
}

func TestBuildMatchQuery(t *testing.T) {
	tests := []struct {
		name  string
		query string
		want  string
	}{
		{name: "empty", query: "   ", want: ""},
		{name: "single term", query: "invoice", want: `"invoice"`},
		{name: "multiple terms", query: "kira sozlesmesi", want: `"kira" "sozlesmesi"`},
		{name: "escapes quotes", query: `contract "signed"`, want: `"contract" """signed"""`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := search.BuildMatchQuery(tt.query); got != tt.want {
				t.Fatalf("BuildMatchQuery(%q) = %q, want %q", tt.query, got, tt.want)
			}
		})
	}
}

func TestSQLiteIndexRoundTrip(t *testing.T) {
	opened, err := store.Open(context.Background(), store.Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer opened.Close()

	index := search.NewSQLiteIndex(opened)
	doc := search.IndexedDocument{
		DocumentID:       1,
		Title:            "Elektromanyetik Rezonans",
		OriginalFilename: "rapor.pdf",
		DisplayName:      "Rapor",
		Tags:             "fizik deney",
		TextContent:      "rezonans devre lc",
	}

	if err := index.Index(context.Background(), doc); err != nil {
		t.Fatalf("Index returned error: %v", err)
	}

	results, err := index.Search(context.Background(), "rezonans", 10)
	if err != nil {
		t.Fatalf("Search returned error: %v", err)
	}
	if len(results) != 1 || results[0].DocumentID != doc.DocumentID {
		t.Fatalf("Search returned %+v, want one result with id %d", results, doc.DocumentID)
	}

	if err := index.Remove(context.Background(), doc.DocumentID); err != nil {
		t.Fatalf("Remove returned error: %v", err)
	}

	results, err = index.Search(context.Background(), "rezonans", 10)
	if err != nil {
		t.Fatalf("Search after delete returned error: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("Search after delete returned %+v, want no results", results)
	}
}

func TestSQLiteIndexUpdateTags(t *testing.T) {
	opened, err := store.Open(context.Background(), store.Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer opened.Close()

	index := search.NewSQLiteIndex(opened)
	doc := search.IndexedDocument{
		DocumentID:       1,
		Title:            "Lab Notes",
		OriginalFilename: "lab.txt",
		DisplayName:      "lab.txt",
		TextContent:      "oscilloscope",
	}
	if err := index.Index(context.Background(), doc); err != nil {
		t.Fatalf("Index returned error: %v", err)
	}
	if err := index.UpdateTags(context.Background(), doc.DocumentID, "physics-lab"); err != nil {
		t.Fatalf("UpdateTags returned error: %v", err)
	}

	results, err := index.Search(context.Background(), "physics-lab", 10)
	if err != nil {
		t.Fatalf("Search returned error: %v", err)
	}
	if len(results) != 1 || results[0].DocumentID != doc.DocumentID {
		t.Fatalf("Search returned %+v, want one result with id %d", results, doc.DocumentID)
	}

	if err := index.UpdateTags(context.Background(), doc.DocumentID, ""); err != nil {
		t.Fatalf("UpdateTags clear returned error: %v", err)
	}
	results, err = index.Search(context.Background(), "physics-lab", 10)
	if err != nil {
		t.Fatalf("Search after clear returned error: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("Search after clear returned %+v, want no results", results)
	}
}
