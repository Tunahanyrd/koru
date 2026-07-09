package frontend

import (
	"strings"
	"testing"

	"koru/internal/document"
	"koru/internal/store/jobs"
)

func TestJobNotificationTransitions(t *testing.T) {
	m := &model{snapshot: Snapshot{
		Documents: []DocumentCard{{
			Document: document.Document{ID: 7, DisplayName: "scan.pdf"},
		}},
		Jobs: []jobs.Job{{
			ID:         1,
			DocumentID: 7,
			Kind:       jobs.KindOCR,
			Status:     jobs.StatusQueued,
		}},
	}}

	next := Snapshot{
		Documents: m.snapshot.Documents,
		Jobs: []jobs.Job{{
			ID:         1,
			DocumentID: 7,
			Kind:       jobs.KindOCR,
			Status:     jobs.StatusDone,
		}},
	}
	got := m.notificationForSnapshotChange(next)
	if !strings.Contains(got, "OCR finished") || !strings.Contains(got, "scan.pdf") {
		t.Fatalf("notification = %q", got)
	}
}

func TestDocumentStatusNotification(t *testing.T) {
	m := &model{snapshot: Snapshot{
		Documents: []DocumentCard{{
			Document: document.Document{ID: 9, DisplayName: "photo.png", Status: document.StatusProcessing},
		}},
	}}
	next := Snapshot{
		Documents: []DocumentCard{{
			Document: document.Document{ID: 9, DisplayName: "photo.png", Status: document.StatusReady},
		}},
	}
	got := m.notificationForSnapshotChange(next)
	if !strings.Contains(got, "Document ready") || !strings.Contains(got, "photo.png") {
		t.Fatalf("notification = %q", got)
	}
}

func TestHasLiveWork(t *testing.T) {
	m := &model{snapshot: Snapshot{
		Jobs: []jobs.Job{{Status: jobs.StatusRunning}},
	}}
	if !m.hasLiveWork() {
		t.Fatalf("running job should require live work")
	}

	m.snapshot = Snapshot{
		Documents: []DocumentCard{{Document: document.Document{Status: document.StatusProcessing}}},
	}
	if !m.hasLiveWork() {
		t.Fatalf("processing document should require live work")
	}

	m.snapshot = Snapshot{
		Jobs: []jobs.Job{{Status: jobs.StatusDone}},
	}
	if m.hasLiveWork() {
		t.Fatalf("done job should not require live work")
	}
}
