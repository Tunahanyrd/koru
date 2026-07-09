package frontend

import (
	"testing"

	"koru/internal/document"
)

func TestVisibleDocumentsSearchAndTagFilter(t *testing.T) {
	m := &model{
		snapshot: Snapshot{Documents: []DocumentCard{
			{
				Document:   document.Document{ID: 1, DisplayName: "invoice.txt", MimeType: "text/plain", Status: document.StatusImported},
				Tags:       []string{"finance"},
				OCRPreview: "paid july invoice",
			},
			{
				Document:      document.Document{ID: 2, DisplayName: "notes.txt", MimeType: "text/plain", Status: document.StatusImported},
				Tags:          []string{"personal"},
				SearchPreview: "full text body contains hiddenneedle only here",
			},
		}},
		filterTag: "finance",
	}
	m.search.SetText("july")

	visible := m.visibleDocuments()
	if len(visible) != 1 || visible[0].Document.ID != 1 {
		t.Fatalf("visible = %+v, want only document 1", visible)
	}

	m.clearFilters()
	visible = m.visibleDocuments()
	if len(visible) != 2 {
		t.Fatalf("visible after clear = %d, want 2", len(visible))
	}
	if m.board.Layout != layoutFree {
		t.Fatalf("layout after clear = %s, want free", m.board.Layout)
	}

	m.search.SetText("hiddenneedle")
	visible = m.visibleDocuments()
	if len(visible) != 1 || visible[0].Document.ID != 2 {
		t.Fatalf("content search visible = %+v, want only document 2", visible)
	}
}

func TestTagDialogSuggestionsExcludeCurrentTags(t *testing.T) {
	m := &model{
		snapshot: Snapshot{
			Documents: []DocumentCard{
				{Document: document.Document{ID: 10, DisplayName: "scan.pdf"}, Tags: []string{"finance"}},
			},
			Tags: []document.Tag{
				{Name: "finance"},
				{Name: "tax-2026"},
				{Name: "travel"},
			},
		},
	}
	m.tagDialog.DocumentID = 10
	m.tagDialog.Editor.SetText("tax")

	got := m.tagDialogSuggestions(4)
	if len(got) != 1 || got[0] != "tax-2026" {
		t.Fatalf("suggestions = %#v, want [tax-2026]", got)
	}
}
