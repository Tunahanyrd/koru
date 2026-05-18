package store

import (
	"context"
	"database/sql"
	"testing"
)

func TestOpenAppliesSchema(t *testing.T) {
	database, err := Open(context.Background(), Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer database.Close()

	assertTableExists(t, database, "documents")
	assertTableExists(t, database, "document_fts")
}

func TestForeignKeysEnabled(t *testing.T) {
	database, err := Open(context.Background(), Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer database.Close()

	var enabled int
	if err := database.QueryRow(`PRAGMA foreign_keys;`).Scan(&enabled); err != nil {
		t.Fatalf("query foreign_keys pragma: %v", err)
	}
	if enabled != 1 {
		t.Fatalf("foreign_keys = %d, want 1", enabled)
	}
}

func assertTableExists(t *testing.T, database *sql.DB, name string) {
	t.Helper()

	var count int
	err := database.QueryRow(
		`SELECT COUNT(*) FROM sqlite_master WHERE name = ?;`,
		name,
	).Scan(&count)
	if err != nil {
		t.Fatalf("query sqlite_master for %s: %v", name, err)
	}
	if count != 1 {
		t.Fatalf("table %s count = %d, want 1", name, count)
	}
}
