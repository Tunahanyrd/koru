package documents

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"koru/internal/store"

	_ "modernc.org/sqlite"
)

func openGraphTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if _, err := db.Exec(store.InitialSchema); err != nil {
		db.Close()
		t.Fatalf("create schema: %v", err)
	}
	return db
}

func TestDocumentRepository_GraphNoTagsMeansNoEdges(t *testing.T) {
	db := openGraphTestDB(t)
	defer db.Close()

	ctx := context.Background()
	seedGraphBlob(t, db, 1)
	seedGraphDocument(t, db, 1, 1, "a.txt", false)
	seedGraphDocument(t, db, 2, 1, "b.txt", false)

	graph, err := New(db).Graph(ctx)
	if err != nil {
		t.Fatalf("Graph: %v", err)
	}

	if len(graph.Nodes) != 2 {
		t.Fatalf("nodes = %d, want 2", len(graph.Nodes))
	}
	if len(graph.Edges) != 0 {
		t.Fatalf("edges = %+v, want none", graph.Edges)
	}
}

func TestDocumentRepository_GraphSharedTagEdges(t *testing.T) {
	db := openGraphTestDB(t)
	defer db.Close()

	ctx := context.Background()
	seedGraphBlob(t, db, 1)
	seedGraphDocument(t, db, 1, 1, "a.txt", false)
	seedGraphDocument(t, db, 2, 1, "b.txt", false)
	seedGraphDocument(t, db, 3, 1, "c.txt", false)
	seedGraphTag(t, db, 1, "invoice")
	seedGraphTag(t, db, 2, "tax")
	seedGraphDocumentTag(t, db, 1, 1)
	seedGraphDocumentTag(t, db, 1, 2)
	seedGraphDocumentTag(t, db, 2, 1)
	seedGraphDocumentTag(t, db, 2, 2)
	seedGraphDocumentTag(t, db, 3, 2)

	graph, err := New(db).Graph(ctx)
	if err != nil {
		t.Fatalf("Graph: %v", err)
	}

	if len(graph.Nodes) != 3 {
		t.Fatalf("nodes = %d, want 3", len(graph.Nodes))
	}
	if got := graph.Nodes[0].Tags; len(got) != 2 || got[0] != "invoice" || got[1] != "tax" {
		t.Fatalf("node 1 tags = %+v, want [invoice tax]", got)
	}

	if len(graph.Edges) != 3 {
		t.Fatalf("edges = %+v, want 3", graph.Edges)
	}

	assertGraphEdge(t, graph.Edges[0].FromDocumentID, graph.Edges[0].ToDocumentID, graph.Edges[0].Reasons, 1, 2, []string{"invoice", "tax"})
	assertGraphEdge(t, graph.Edges[1].FromDocumentID, graph.Edges[1].ToDocumentID, graph.Edges[1].Reasons, 1, 3, []string{"tax"})
	assertGraphEdge(t, graph.Edges[2].FromDocumentID, graph.Edges[2].ToDocumentID, graph.Edges[2].Reasons, 2, 3, []string{"tax"})
}

func TestDocumentRepository_GraphExcludesDeletedDocuments(t *testing.T) {
	db := openGraphTestDB(t)
	defer db.Close()

	ctx := context.Background()
	seedGraphBlob(t, db, 1)
	seedGraphDocument(t, db, 1, 1, "a.txt", false)
	seedGraphDocument(t, db, 2, 1, "b.txt", true)
	seedGraphTag(t, db, 1, "invoice")
	seedGraphDocumentTag(t, db, 1, 1)
	seedGraphDocumentTag(t, db, 2, 1)

	graph, err := New(db).Graph(ctx)
	if err != nil {
		t.Fatalf("Graph: %v", err)
	}

	if len(graph.Nodes) != 1 {
		t.Fatalf("nodes = %+v, want only active document", graph.Nodes)
	}
	if graph.Nodes[0].Document.ID != 1 {
		t.Fatalf("node id = %d, want 1", graph.Nodes[0].Document.ID)
	}
	if len(graph.Edges) != 0 {
		t.Fatalf("edges = %+v, want none", graph.Edges)
	}
}

func seedGraphBlob(t *testing.T, db *sql.DB, id int64) {
	t.Helper()

	now := store.FormatDBTime(time.Now().UTC())
	_, err := db.Exec(`
		INSERT INTO blobs (id, source_sha256, stored_sha256, relative_path, original_size, stored_size, mime_type, compression, created_at)
		VALUES (?, ?, ?, ?, 1, 1, 'text/plain', 'none', ?)`,
		id,
		fmt.Sprintf("source-%d", id),
		fmt.Sprintf("stored-%d", id),
		"blobs/test.blob",
		now,
	)
	if err != nil {
		t.Fatalf("seed blob: %v", err)
	}
}

func seedGraphDocument(t *testing.T, db *sql.DB, id, blobID int64, name string, deleted bool) {
	t.Helper()

	now := store.FormatDBTime(time.Now().UTC())
	var deletedAt any
	if deleted {
		deletedAt = now
	}

	_, err := db.Exec(`
		INSERT INTO documents (
			id, blob_id, title, original_filename, display_name, extension, mime_type,
			status, created_at, updated_at, imported_at, deleted_at
		)
		VALUES (?, ?, ?, ?, ?, '.txt', 'text/plain', 'ready', ?, ?, ?, ?)`,
		id, blobID, name, name, name, now, now, now, deletedAt,
	)
	if err != nil {
		t.Fatalf("seed document: %v", err)
	}
}

func seedGraphTag(t *testing.T, db *sql.DB, id int64, name string) {
	t.Helper()

	_, err := db.Exec(
		`INSERT INTO tags (id, name, created_at) VALUES (?, ?, ?)`,
		id,
		name,
		store.FormatDBTime(time.Now().UTC()),
	)
	if err != nil {
		t.Fatalf("seed tag: %v", err)
	}
}

func seedGraphDocumentTag(t *testing.T, db *sql.DB, documentID, tagID int64) {
	t.Helper()

	if _, err := db.Exec(`INSERT INTO document_tags (document_id, tag_id) VALUES (?, ?)`, documentID, tagID); err != nil {
		t.Fatalf("seed document tag: %v", err)
	}
}

func assertGraphEdge(t *testing.T, gotFrom, gotTo int64, gotReasons []string, wantFrom, wantTo int64, wantReasons []string) {
	t.Helper()

	if gotFrom != wantFrom || gotTo != wantTo {
		t.Fatalf("edge = %d -> %d, want %d -> %d", gotFrom, gotTo, wantFrom, wantTo)
	}
	if len(gotReasons) != len(wantReasons) {
		t.Fatalf("edge reasons = %+v, want %+v", gotReasons, wantReasons)
	}
	for i := range wantReasons {
		if gotReasons[i] != wantReasons[i] {
			t.Fatalf("edge reasons = %+v, want %+v", gotReasons, wantReasons)
		}
	}
}
