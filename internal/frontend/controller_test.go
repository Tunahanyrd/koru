package frontend

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"koru/internal/backup"
	"koru/internal/document"
	"koru/internal/search"
	"koru/internal/store"
	"koru/internal/store/documents"
)

type fakeDialogs struct {
	importPaths      []string
	backupPath       string
	exportDir        string
	restoreDir       string
	tag              string
	confirmDelete    bool
	confirmOverwrite bool
	confirmMove      bool
	err              error
}

func (f fakeDialogs) Available() bool { return f.err == nil }

func (f fakeDialogs) SelectImportFiles(context.Context) ([]string, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.importPaths, nil
}

func (f fakeDialogs) SelectBackupFile(context.Context) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return f.backupPath, nil
}

func (f fakeDialogs) CreateExportFile(context.Context, string) (io.WriteCloser, error) {
	if f.err != nil {
		return nil, f.err
	}
	return nil, ErrDialogUnavailable
}

func (f fakeDialogs) SelectExportDirectory(context.Context) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return f.exportDir, nil
}

func (f fakeDialogs) SelectRestoreDirectory(context.Context) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return f.restoreDir, nil
}

func (f fakeDialogs) SelectDataDirectoryTarget(context.Context) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return f.restoreDir, nil
}

func (f fakeDialogs) PromptTag(context.Context, DocumentCard) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return f.tag, nil
}

func (f fakeDialogs) ConfirmDelete(context.Context, DocumentCard) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	return f.confirmDelete, nil
}

func (f fakeDialogs) ConfirmOverwrite(context.Context, string) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	return f.confirmOverwrite, nil
}

func (f fakeDialogs) ConfirmDataDirectoryMove(context.Context, string, string) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	return f.confirmMove, nil
}

type fakeOpener struct {
	path string
}

func (f *fakeOpener) Open(path string) error {
	f.path = path
	return nil
}

func TestActionControllerRealDocumentFlow(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	input := filepath.Join(t.TempDir(), "note.txt")
	if err := os.WriteFile(input, []byte("controller flow document"), 0o644); err != nil {
		t.Fatalf("write input: %v", err)
	}
	exportDir := t.TempDir()
	opener := &fakeOpener{}
	controller := NewActionController(Config{
		DataDir: dataDir,
		Dialogs: fakeDialogs{
			exportDir:        exportDir,
			tag:              "Project Alpha",
			confirmDelete:    true,
			confirmOverwrite: true,
		},
		Opener: opener,
		Now: func() time.Time {
			return time.Date(2026, 7, 9, 12, 34, 56, 0, time.UTC)
		},
	})

	if msg, err := controller.ImportFiles(ctx, []string{input}); err != nil || msg == "" {
		t.Fatalf("import msg=%q err=%v", msg, err)
	}
	snapshot, err := LoadSnapshot(ctx, Config{DataDir: dataDir})
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if len(snapshot.Documents) != 1 {
		t.Fatalf("documents = %d, want 1", len(snapshot.Documents))
	}
	docID := snapshot.Documents[0].Document.ID

	if msg, err := controller.AddTag(ctx, docID, "Project Alpha"); err != nil || msg == "" {
		t.Fatalf("tag msg=%q err=%v", msg, err)
	}
	assertIndexedTag(t, dataDir, docID, "project-alpha")
	if msg, err := controller.RemoveTag(ctx, docID, "Project Alpha"); err != nil || msg == "" {
		t.Fatalf("remove tag msg=%q err=%v", msg, err)
	}
	assertIndexedTagMissing(t, dataDir, docID, "project-alpha")

	existingExport := filepath.Join(exportDir, "note.txt")
	if err := os.WriteFile(existingExport, []byte("old"), 0o644); err != nil {
		t.Fatalf("write existing export: %v", err)
	}
	if msg, err := controller.ExportDocument(ctx, docID, exportDir); err != nil || msg == "" {
		t.Fatalf("export msg=%q err=%v", msg, err)
	}
	exported, err := os.ReadFile(existingExport)
	if err != nil {
		t.Fatalf("read export: %v", err)
	}
	if string(exported) != "controller flow document" {
		t.Fatalf("exported content = %q", exported)
	}

	if msg, err := controller.OpenDocument(ctx, docID); err != nil || msg == "" {
		t.Fatalf("open msg=%q err=%v", msg, err)
	}
	if opener.path == "" {
		t.Fatalf("opener path was not set")
	}
	if _, err := os.Stat(opener.path); err != nil {
		t.Fatalf("opened path stat: %v", err)
	}

	if msg, err := controller.CreateBackup(ctx); err != nil || msg == "" {
		t.Fatalf("backup msg=%q err=%v", msg, err)
	}
	backupPath := filepath.Join(dataDir, "backups", "koru-20260709-123456.tar.gz")
	if _, err := os.Stat(backupPath); err != nil {
		t.Fatalf("backup stat: %v", err)
	}
	restoreDir := filepath.Join(t.TempDir(), "restored")
	if msg, err := controller.RestoreBackup(ctx, backupPath, restoreDir, false); err != nil || msg == "" {
		t.Fatalf("restore backup msg=%q err=%v", msg, err)
	}
	if _, err := os.Stat(filepath.Join(restoreDir, "koru.db")); err != nil {
		t.Fatalf("restored db stat: %v", err)
	}
	restoredSnapshot, err := LoadSnapshot(ctx, Config{DataDir: restoreDir})
	if err != nil {
		t.Fatalf("restored snapshot: %v", err)
	}
	if len(restoredSnapshot.Documents) != 1 {
		t.Fatalf("restored documents = %d, want 1", len(restoredSnapshot.Documents))
	}
	if restoredSnapshot.Documents[0].Document.DisplayName != "note.txt" {
		t.Fatalf("restored document name = %q", restoredSnapshot.Documents[0].Document.DisplayName)
	}
	if restoredSnapshot.Documents[0].StoredObject.RelativePath == "" {
		t.Fatalf("restored stored object path is empty")
	}
	if restoredSnapshot.Documents[0].SearchPreview != "controller flow document" {
		t.Fatalf("restored search preview = %q", restoredSnapshot.Documents[0].SearchPreview)
	}
	occupiedRestoreDir := filepath.Join(t.TempDir(), "occupied")
	if err := os.MkdirAll(occupiedRestoreDir, 0o755); err != nil {
		t.Fatalf("mkdir occupied restore dir: %v", err)
	}
	marker := filepath.Join(occupiedRestoreDir, "marker.txt")
	if err := os.WriteFile(marker, []byte("occupied"), 0o644); err != nil {
		t.Fatalf("write occupied marker: %v", err)
	}
	if _, err := controller.RestoreBackup(ctx, backupPath, occupiedRestoreDir, false); !errors.Is(err, backup.ErrRestoreDestinationNotEmpty) {
		t.Fatalf("restore into occupied dir err=%v, want ErrRestoreDestinationNotEmpty", err)
	}
	if msg, err := controller.RestoreBackup(ctx, backupPath, occupiedRestoreDir, true); err != nil || msg == "" {
		t.Fatalf("force restore msg=%q err=%v", msg, err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("force restore should replace occupied dir marker, stat err=%v", err)
	}
	forcedSnapshot, err := LoadSnapshot(ctx, Config{DataDir: occupiedRestoreDir})
	if err != nil {
		t.Fatalf("forced restored snapshot: %v", err)
	}
	if len(forcedSnapshot.Documents) != 1 {
		t.Fatalf("forced restored documents = %d, want 1", len(forcedSnapshot.Documents))
	}
	if msg, err := controller.DeleteBackup(ctx, backupPath); err != nil || msg == "" {
		t.Fatalf("delete backup msg=%q err=%v", msg, err)
	}
	if _, err := os.Stat(backupPath); !os.IsNotExist(err) {
		t.Fatalf("backup should be removed, stat err=%v", err)
	}
	outsideBackup := filepath.Join(t.TempDir(), "outside.tar.gz")
	if err := os.WriteFile(outsideBackup, []byte("outside"), 0o644); err != nil {
		t.Fatalf("write outside backup: %v", err)
	}
	if _, err := controller.DeleteBackup(ctx, outsideBackup); err == nil {
		t.Fatalf("outside backup delete should fail")
	}

	report, msg, err := controller.RunDoctor(ctx)
	if err != nil || msg == "" {
		t.Fatalf("doctor msg=%q err=%v", msg, err)
	}
	if !strings.Contains(msg, "quick scan") || !strings.Contains(msg, "findings") {
		t.Fatalf("doctor message does not explain report-only scan: %q", msg)
	}
	if report.CheckedDocs != 1 {
		t.Fatalf("checked docs = %d, want 1", report.CheckedDocs)
	}

	if msg, err := controller.UpdateActiveWorkers(ctx, 3); err != nil || msg == "" {
		t.Fatalf("active workers msg=%q err=%v", msg, err)
	}
	if msg, err := controller.UpdateDoctorMaxConcurrency(ctx, 6); err != nil || msg == "" {
		t.Fatalf("doctor concurrency msg=%q err=%v", msg, err)
	}
	snapshot, err = LoadSnapshot(ctx, Config{DataDir: dataDir})
	if err != nil {
		t.Fatalf("snapshot after settings update: %v", err)
	}
	if snapshot.Settings.ActiveWorkers != 3 || snapshot.Settings.DoctorMaxConcurrency != 6 {
		t.Fatalf("settings = %+v, want workers=3 doctor=6", snapshot.Settings)
	}

	if msg, err := controller.DeleteDocument(ctx, docID); err != nil || msg == "" {
		t.Fatalf("delete msg=%q err=%v", msg, err)
	}
	snapshot, err = LoadSnapshot(ctx, Config{DataDir: dataDir})
	if err != nil {
		t.Fatalf("snapshot after delete: %v", err)
	}
	if len(snapshot.Documents) != 0 {
		t.Fatalf("documents after delete = %d, want 0", len(snapshot.Documents))
	}
	if len(snapshot.Trash) != 1 || snapshot.Trash[0].Document.ID != docID {
		t.Fatalf("trash after delete = %+v, want doc %d", snapshot.Trash, docID)
	}
	if msg, err := controller.RestoreDocument(ctx, docID); err != nil || msg == "" {
		t.Fatalf("restore document msg=%q err=%v", msg, err)
	}
	snapshot, err = LoadSnapshot(ctx, Config{DataDir: dataDir})
	if err != nil {
		t.Fatalf("snapshot after restore document: %v", err)
	}
	if len(snapshot.Documents) != 1 {
		t.Fatalf("documents after restore = %d, want 1", len(snapshot.Documents))
	}
	if len(snapshot.Trash) != 0 {
		t.Fatalf("trash after restore = %d, want 0", len(snapshot.Trash))
	}
}

func TestActionControllerQueueOCR(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	input := filepath.Join(t.TempDir(), "pixel.png")
	if err := os.WriteFile(input, tinyPNG(), 0o644); err != nil {
		t.Fatalf("write png: %v", err)
	}
	controller := NewActionController(Config{DataDir: dataDir})
	if msg, err := controller.ImportFiles(ctx, []string{input}); err != nil || msg == "" {
		t.Fatalf("import png msg=%q err=%v", msg, err)
	}
	snapshot, err := LoadSnapshot(ctx, Config{DataDir: dataDir})
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if len(snapshot.Documents) != 1 {
		t.Fatalf("documents = %d, want 1", len(snapshot.Documents))
	}
	docID := snapshot.Documents[0].Document.ID
	if msg, err := controller.QueueOCR(ctx, docID); err != nil || msg == "" {
		t.Fatalf("queue ocr msg=%q err=%v", msg, err)
	}
	snapshot, err = LoadSnapshot(ctx, Config{DataDir: dataDir})
	if err != nil {
		t.Fatalf("snapshot after queue: %v", err)
	}
	if snapshot.Documents[0].Document.Status != document.StatusProcessing {
		t.Fatalf("status = %s, want processing", snapshot.Documents[0].Document.Status)
	}
	if len(snapshot.Jobs) < 2 {
		t.Fatalf("jobs = %d, want initial import OCR plus requeue", len(snapshot.Jobs))
	}
}

func TestSaveBoardNodePersistsPosition(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	input := filepath.Join(t.TempDir(), "board.txt")
	if err := os.WriteFile(input, []byte("board document"), 0o644); err != nil {
		t.Fatalf("write input: %v", err)
	}
	controller := NewActionController(Config{DataDir: dataDir, Dialogs: fakeDialogs{confirmDelete: true}})
	if _, err := controller.ImportFiles(ctx, []string{input}); err != nil {
		t.Fatalf("import: %v", err)
	}
	snapshot, err := LoadSnapshot(ctx, Config{DataDir: dataDir})
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	docID := snapshot.Documents[0].Document.ID
	if _, err := controller.SaveBoardNode(ctx, document.BoardNode{
		BoardName:  defaultBoardName,
		DocumentID: docID,
		X:          321,
		Y:          654,
		Pinned:     true,
	}); err != nil {
		t.Fatalf("save board node: %v", err)
	}
	snapshot, err = LoadSnapshot(ctx, Config{DataDir: dataDir})
	if err != nil {
		t.Fatalf("reload snapshot: %v", err)
	}
	if snapshot.Documents[0].Node.X != 321 || snapshot.Documents[0].Node.Y != 654 {
		t.Fatalf("node = %.0f,%.0f want 321,654", snapshot.Documents[0].Node.X, snapshot.Documents[0].Node.Y)
	}
}

func TestDeleteDocumentConfirmedBypassesNativeDialog(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	input := filepath.Join(t.TempDir(), "delete.txt")
	if err := os.WriteFile(input, []byte("delete without native dialog"), 0o644); err != nil {
		t.Fatalf("write input: %v", err)
	}
	controller := NewActionController(Config{
		DataDir: dataDir,
		Dialogs: fakeDialogs{
			err: ErrDialogUnavailable,
		},
	})
	if _, err := controller.ImportFiles(ctx, []string{input}); err != nil {
		t.Fatalf("import: %v", err)
	}
	snapshot, err := LoadSnapshot(ctx, Config{DataDir: dataDir})
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	docID := snapshot.Documents[0].Document.ID

	if _, err := controller.DeleteDocument(ctx, docID); err == nil {
		t.Fatalf("DeleteDocument should still require native confirmation when called directly")
	}
	if msg, err := controller.DeleteDocumentConfirmed(ctx, docID); err != nil || msg == "" {
		t.Fatalf("DeleteDocumentConfirmed msg=%q err=%v", msg, err)
	}
	snapshot, err = LoadSnapshot(ctx, Config{DataDir: dataDir})
	if err != nil {
		t.Fatalf("snapshot after delete: %v", err)
	}
	if len(snapshot.Documents) != 0 {
		t.Fatalf("documents after delete = %d, want 0", len(snapshot.Documents))
	}
	if len(snapshot.Trash) != 1 || snapshot.Trash[0].Document.ID != docID {
		t.Fatalf("trash after delete = %+v, want doc %d", snapshot.Trash, docID)
	}
	if msg, err := controller.PermanentlyDeleteDocument(ctx, docID); err != nil || msg == "" {
		t.Fatalf("PermanentlyDeleteDocument msg=%q err=%v", msg, err)
	}
	snapshot, err = LoadSnapshot(ctx, Config{DataDir: dataDir})
	if err != nil {
		t.Fatalf("snapshot after permanent delete: %v", err)
	}
	if len(snapshot.Documents) != 0 || len(snapshot.Trash) != 0 {
		t.Fatalf("snapshot after permanent delete documents=%d trash=%d, want 0/0", len(snapshot.Documents), len(snapshot.Trash))
	}
}

func TestActionControllerOpensStorageDirectories(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	opener := &fakeOpener{}
	controller := NewActionController(Config{DataDir: dataDir, Opener: opener})

	if msg, err := controller.OpenBackupDirectory(ctx); err != nil || msg == "" {
		t.Fatalf("open backup dir msg=%q err=%v", msg, err)
	}
	if opener.path != filepath.Join(dataDir, "backups") {
		t.Fatalf("opened backup path = %q", opener.path)
	}
	if _, err := os.Stat(opener.path); err != nil {
		t.Fatalf("backup dir stat: %v", err)
	}

	if msg, err := controller.OpenTempDirectory(ctx); err != nil || msg == "" {
		t.Fatalf("open temp dir msg=%q err=%v", msg, err)
	}
	if opener.path != filepath.Join(dataDir, "tmp") {
		t.Fatalf("opened temp path = %q", opener.path)
	}
	if _, err := os.Stat(opener.path); err != nil {
		t.Fatalf("temp dir stat: %v", err)
	}
}

func TestMigrateDataDirectoryCopiesVerifiesAndRemovesSource(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	dataDir := filepath.Join(root, "old-data")
	input := filepath.Join(t.TempDir(), "move.txt")
	if err := os.WriteFile(input, []byte("move data directory"), 0o644); err != nil {
		t.Fatalf("write input: %v", err)
	}
	targetDir := filepath.Join(root, "new-data")
	controller := NewActionController(Config{
		DataDir: dataDir,
		Dialogs: fakeDialogs{
			restoreDir:  targetDir,
			confirmMove: true,
		},
	})
	if _, err := controller.ImportFiles(ctx, []string{input}); err != nil {
		t.Fatalf("import: %v", err)
	}
	extraPath := filepath.Join(dataDir, "tmp", "marker.txt")
	if err := os.MkdirAll(filepath.Dir(extraPath), 0o755); err != nil {
		t.Fatalf("mkdir marker: %v", err)
	}
	if err := os.WriteFile(extraPath, []byte("marker"), 0o644); err != nil {
		t.Fatalf("write marker: %v", err)
	}

	msg, err := controller.MigrateDataDirectoryWithDialog(ctx)
	if err != nil || msg == "" {
		t.Fatalf("migrate msg=%q err=%v", msg, err)
	}
	if _, err := os.Stat(dataDir); !os.IsNotExist(err) {
		t.Fatalf("old data dir stat err = %v, want not exist", err)
	}
	if _, err := os.Stat(filepath.Join(targetDir, "koru.db")); err != nil {
		t.Fatalf("new db stat: %v", err)
	}
	if content, err := os.ReadFile(filepath.Join(targetDir, "tmp", "marker.txt")); err != nil || string(content) != "marker" {
		t.Fatalf("migrated marker content=%q err=%v", content, err)
	}
	snapshot, err := LoadSnapshot(ctx, Config{DataDir: targetDir})
	if err != nil {
		t.Fatalf("snapshot after migration: %v", err)
	}
	if len(snapshot.Documents) != 1 {
		t.Fatalf("documents after migration = %d, want 1", len(snapshot.Documents))
	}
	if controller.cfg.DataDir != targetDir {
		t.Fatalf("controller data dir = %q, want %q", controller.cfg.DataDir, targetDir)
	}
}

func assertIndexedTag(t *testing.T, dataDir string, docID int64, tag string) {
	t.Helper()
	ctx := context.Background()
	db, err := store.Open(ctx, store.Config{DataDir: dataDir, File: "koru.db"})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	index := search.NewSQLiteIndex(db)
	results, err := index.Search(ctx, tag, 10)
	if err != nil {
		t.Fatalf("search tag: %v", err)
	}
	if len(results) != 1 || results[0].DocumentID != docID {
		t.Fatalf("tag search results = %+v, want doc %d", results, docID)
	}

	repo := documents.New(db)
	tagsText, err := repo.GetTagsString(ctx, docID)
	if err != nil {
		t.Fatalf("tags string: %v", err)
	}
	if tagsText != tag {
		t.Fatalf("tags string = %q, want %q", tagsText, tag)
	}
}

func assertIndexedTagMissing(t *testing.T, dataDir string, docID int64, tag string) {
	t.Helper()
	ctx := context.Background()
	db, err := store.Open(ctx, store.Config{DataDir: dataDir, File: "koru.db"})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	index := search.NewSQLiteIndex(db)
	results, err := index.Search(ctx, tag, 10)
	if err != nil {
		t.Fatalf("search tag: %v", err)
	}
	for _, result := range results {
		if result.DocumentID == docID {
			t.Fatalf("tag search still returned doc %d: %+v", docID, results)
		}
	}

	repo := documents.New(db)
	tagsText, err := repo.GetTagsString(ctx, docID)
	if err != nil {
		t.Fatalf("tags string: %v", err)
	}
	if tagsText != "" {
		t.Fatalf("tags string = %q, want empty", tagsText)
	}
}

func tinyPNG() []byte {
	return []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53,
		0xde, 0x00, 0x00, 0x00, 0x0c, 0x49, 0x44, 0x41,
		0x54, 0x08, 0xd7, 0x63, 0xf8, 0xff, 0xff, 0x3f,
		0x00, 0x05, 0xfe, 0x02, 0xfe, 0xdc, 0xcc, 0x59,
		0xe7, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e,
		0x44, 0xae, 0x42, 0x60, 0x82,
	}
}
