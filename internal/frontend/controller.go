package frontend

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"koru/internal/backup"
	"koru/internal/blob"
	"koru/internal/doctor"
	"koru/internal/document"
	"koru/internal/search"
	"koru/internal/store"
	"koru/internal/store/documents"
	"koru/internal/store/jobs"
	"koru/internal/store/tags"
)

var (
	ErrNoSelection       = errors.New("no document selected")
	ErrDialogCanceled    = errors.New("dialog canceled")
	ErrDialogUnavailable = errors.New("native dialog unavailable")
)

type DialogService interface {
	Available() bool
	SelectImportFiles(ctx context.Context) ([]string, error)
	SelectBackupFile(ctx context.Context) (string, error)
	CreateExportFile(ctx context.Context, name string) (io.WriteCloser, error)
	SelectExportDirectory(ctx context.Context) (string, error)
	SelectRestoreDirectory(ctx context.Context) (string, error)
	SelectDataDirectoryTarget(ctx context.Context) (string, error)
	PromptTag(ctx context.Context, card DocumentCard) (string, error)
	ConfirmDelete(ctx context.Context, card DocumentCard) (bool, error)
	ConfirmOverwrite(ctx context.Context, path string) (bool, error)
	ConfirmDataDirectoryMove(ctx context.Context, from, to string) (bool, error)
}

type FileOpener interface {
	Open(path string) error
}

type ActionController struct {
	cfg     Config
	dialogs DialogService
	opener  FileOpener
	now     func() time.Time
}

type actionResult struct {
	Message  string
	Err      error
	Snapshot *Snapshot
	Health   *doctor.HealthReport
	Close    bool
	Label    string
	DataDir  string
	Live     bool
}

type workspace struct {
	db         *sql.DB
	docRepo    *documents.DocumentRepository
	jobsRepo   jobs.Repository
	tagService *document.TagService
	search     *search.SQLiteIndex
	service    *document.Service
}

func NewActionController(cfg Config) *ActionController {
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	dialogs := cfg.Dialogs
	if dialogs == nil {
		dialogs = NativeDialogs{
			Explorer: cfg.Explorer,
			DataDir:  dataDir(cfg),
			Now:      now,
		}
	}
	opener := cfg.Opener
	if opener == nil {
		opener = PlatformOpener{}
	}
	return &ActionController{
		cfg:     cfg,
		dialogs: dialogs,
		opener:  opener,
		now:     now,
	}
}

func (c *ActionController) ImportWithDialog(ctx context.Context) (string, error) {
	paths, err := c.dialogs.SelectImportFiles(ctx)
	if err != nil {
		return "", err
	}
	return c.ImportFiles(ctx, paths)
}

func (c *ActionController) ImportFiles(ctx context.Context, paths []string) (string, error) {
	paths = cleanPaths(paths)
	if len(paths) == 0 {
		return "", ErrDialogCanceled
	}

	ws, closeDB, err := c.openWorkspace(ctx)
	if err != nil {
		return "", err
	}
	defer closeDB()

	for _, path := range paths {
		if _, err := ws.service.Import(ctx, document.ImportRequest{
			Path:             path,
			Compression:      blob.CompressionAuto,
			CompressionLevel: 3,
			Encryption:       blob.EncryptionNone,
		}); err != nil {
			return "", fmt.Errorf("import %s: %w", path, err)
		}
	}

	if len(paths) == 1 {
		return fmt.Sprintf("imported %s", filepath.Base(paths[0])), nil
	}
	return fmt.Sprintf("imported %d documents", len(paths)), nil
}

func (c *ActionController) OpenDocument(ctx context.Context, documentID int64) (string, error) {
	if documentID <= 0 {
		return "", ErrNoSelection
	}

	ws, closeDB, err := c.openWorkspace(ctx)
	if err != nil {
		return "", err
	}
	defer closeDB()

	doc, _, err := ws.docRepo.GetWithStoredObject(ctx, documentID)
	if err != nil {
		return "", err
	}

	outDir := filepath.Join(dataDir(c.cfg), "tmp", "open", fmt.Sprintf("%d-%s", documentID, c.now().Format("20060102-150405.000000000")))
	if err := ws.service.Export(ctx, documentID, outDir, true); err != nil {
		return "", err
	}

	outPath := filepath.Join(outDir, doc.DisplayName)
	if err := c.opener.Open(outPath); err != nil {
		return "", err
	}
	return fmt.Sprintf("opened %s", doc.DisplayName), nil
}

func (c *ActionController) ExportDocument(ctx context.Context, documentID int64, outDir string) (string, error) {
	if documentID <= 0 {
		return "", ErrNoSelection
	}

	ws, closeDB, err := c.openWorkspace(ctx)
	if err != nil {
		return "", err
	}
	defer closeDB()

	doc, _, err := ws.docRepo.GetWithStoredObject(ctx, documentID)
	if err != nil {
		return "", err
	}

	if strings.TrimSpace(outDir) == "" {
		return c.exportDocumentToWriter(ctx, ws, documentID, doc)
	}
	outDir = strings.TrimSpace(outDir)
	if outDir == "" {
		return "", ErrDialogCanceled
	}

	dest := filepath.Join(outDir, doc.DisplayName)
	overwrite := false
	if _, err := os.Stat(dest); err == nil {
		ok, err := c.dialogs.ConfirmOverwrite(ctx, dest)
		if err != nil {
			return "", err
		}
		if !ok {
			return "", ErrDialogCanceled
		}
		overwrite = true
	} else if err != nil && !os.IsNotExist(err) {
		return "", err
	}

	if err := ws.service.Export(ctx, documentID, outDir, overwrite); err != nil {
		return "", err
	}
	return fmt.Sprintf("exported %s", doc.DisplayName), nil
}

func (c *ActionController) exportDocumentToWriter(ctx context.Context, ws *workspace, documentID int64, doc document.Document) (string, error) {
	writer, err := c.dialogs.CreateExportFile(ctx, doc.DisplayName)
	if err != nil {
		return "", err
	}
	closed := false
	defer func() {
		if !closed {
			_ = writer.Close()
		}
	}()

	outDir := filepath.Join(dataDir(c.cfg), "tmp", "export", fmt.Sprintf("%d-%s", documentID, c.now().Format("20060102-150405.000000000")))
	if err := ws.service.Export(ctx, documentID, outDir, true); err != nil {
		return "", err
	}
	src, err := os.Open(filepath.Join(outDir, doc.DisplayName))
	if err != nil {
		return "", err
	}
	defer src.Close()
	if _, err := io.Copy(writer, src); err != nil {
		return "", err
	}
	if err := writer.Close(); err != nil {
		return "", err
	}
	closed = true
	return fmt.Sprintf("exported %s", doc.DisplayName), nil
}

func (c *ActionController) AddTag(ctx context.Context, documentID int64, tagName string) (string, error) {
	if documentID <= 0 {
		return "", ErrNoSelection
	}

	ws, closeDB, err := c.openWorkspace(ctx)
	if err != nil {
		return "", err
	}
	defer closeDB()

	doc, err := ws.docRepo.Get(ctx, documentID)
	if err != nil {
		return "", err
	}

	if strings.TrimSpace(tagName) == "" {
		tagName, err = c.dialogs.PromptTag(ctx, DocumentCard{Document: doc})
		if err != nil {
			return "", err
		}
	}
	tagName = document.NormalizeTagName(tagName)
	if tagName == "" {
		return "", ErrDialogCanceled
	}

	if err := ws.tagService.AddDocumentTag(ctx, documentID, tagName); err != nil {
		return "", err
	}
	if err := updateIndexedTags(ctx, ws.tagService, ws.search, documentID); err != nil {
		return "", err
	}
	return fmt.Sprintf("tagged %s with %s", doc.DisplayName, tagName), nil
}

func (c *ActionController) RemoveTag(ctx context.Context, documentID int64, tagName string) (string, error) {
	if documentID <= 0 {
		return "", ErrNoSelection
	}

	tagName = document.NormalizeTagName(tagName)
	if tagName == "" {
		return "", ErrDialogCanceled
	}

	ws, closeDB, err := c.openWorkspace(ctx)
	if err != nil {
		return "", err
	}
	defer closeDB()

	doc, err := ws.docRepo.Get(ctx, documentID)
	if err != nil {
		return "", err
	}
	if err := ws.tagService.RemoveDocumentTag(ctx, documentID, tagName); err != nil {
		return "", err
	}
	if err := updateIndexedTags(ctx, ws.tagService, ws.search, documentID); err != nil {
		return "", err
	}
	return fmt.Sprintf("removed %s from %s", tagName, doc.DisplayName), nil
}

func (c *ActionController) QueueOCR(ctx context.Context, documentID int64) (string, error) {
	if documentID <= 0 {
		return "", ErrNoSelection
	}

	ws, closeDB, err := c.openWorkspace(ctx)
	if err != nil {
		return "", err
	}
	defer closeDB()

	doc, err := ws.docRepo.Get(ctx, documentID)
	if err != nil {
		return "", err
	}
	if !documentOCRable(doc) {
		return "", fmt.Errorf("OCR is only available for PDF and image documents")
	}
	if _, err := ws.jobsRepo.CreateJob(ctx, documentID, jobs.KindOCR); err != nil {
		return "", err
	}
	if err := ws.docRepo.UpdateStatus(ctx, documentID, document.StatusProcessing); err != nil {
		return "", err
	}
	return fmt.Sprintf("queued OCR for %s", doc.DisplayName), nil
}

func (c *ActionController) DeleteDocument(ctx context.Context, documentID int64) (string, error) {
	return c.deleteDocument(ctx, documentID, true)
}

func (c *ActionController) DeleteDocumentConfirmed(ctx context.Context, documentID int64) (string, error) {
	return c.deleteDocument(ctx, documentID, false)
}

func (c *ActionController) RestoreDocument(ctx context.Context, documentID int64) (string, error) {
	if documentID <= 0 {
		return "", ErrNoSelection
	}

	ws, closeDB, err := c.openWorkspace(ctx)
	if err != nil {
		return "", err
	}
	defer closeDB()

	doc, err := ws.docRepo.Get(ctx, documentID)
	if err != nil {
		return "", err
	}
	if doc.DeletedAt == nil {
		return fmt.Sprintf("%s is already active", doc.DisplayName), nil
	}
	if err := ws.docRepo.Restore(ctx, documentID); err != nil {
		return "", err
	}
	return fmt.Sprintf("restored %s", doc.DisplayName), nil
}

func (c *ActionController) PermanentlyDeleteDocument(ctx context.Context, documentID int64) (string, error) {
	if documentID <= 0 {
		return "", ErrNoSelection
	}

	ws, closeDB, err := c.openWorkspace(ctx)
	if err != nil {
		return "", err
	}
	defer closeDB()

	doc, err := ws.docRepo.Get(ctx, documentID)
	if err != nil {
		return "", err
	}
	if doc.DeletedAt == nil {
		return "", fmt.Errorf("document must be in trash before permanent delete")
	}
	if err := ws.docRepo.PermanentlyDelete(ctx, documentID); err != nil {
		return "", err
	}
	return fmt.Sprintf("permanently deleted %s", doc.DisplayName), nil
}

func (c *ActionController) deleteDocument(ctx context.Context, documentID int64, confirm bool) (string, error) {
	if documentID <= 0 {
		return "", ErrNoSelection
	}

	ws, closeDB, err := c.openWorkspace(ctx)
	if err != nil {
		return "", err
	}
	defer closeDB()

	doc, err := ws.docRepo.Get(ctx, documentID)
	if err != nil {
		return "", err
	}
	if confirm {
		ok, err := c.dialogs.ConfirmDelete(ctx, DocumentCard{Document: doc})
		if err != nil {
			return "", err
		}
		if !ok {
			return "", ErrDialogCanceled
		}
	}

	if err := ws.docRepo.SoftDelete(ctx, documentID); err != nil {
		return "", err
	}
	return fmt.Sprintf("deleted %s", doc.DisplayName), nil
}

func (c *ActionController) CreateBackup(ctx context.Context) (string, error) {
	ws, closeDB, err := c.openWorkspace(ctx)
	if err != nil {
		return "", err
	}
	defer closeDB()

	backupDir := filepath.Join(dataDir(c.cfg), "backups")
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(backupDir, "koru-"+c.now().Format("20060102-150405")+".tar.gz")
	manifest, err := backup.CreateBackup(ctx, ws.db, dataDir(c.cfg), path, backup.BackupModeArchive, "koru", "v1")
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("backup created %s (%d documents)", filepath.Base(path), manifest.DocumentCount), nil
}

func (c *ActionController) DeleteBackup(ctx context.Context, backupPath string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	backupPath = strings.TrimSpace(backupPath)
	if backupPath == "" {
		return "", fmt.Errorf("backup path is required")
	}
	backupDir, err := filepath.Abs(filepath.Join(dataDir(c.cfg), "backups"))
	if err != nil {
		return "", err
	}
	target, err := filepath.Abs(backupPath)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(backupDir, target)
	if err != nil {
		return "", err
	}
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("backup path is outside the workspace backup directory")
	}
	info, err := os.Stat(target)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		if err := os.RemoveAll(target); err != nil {
			return "", err
		}
	} else if err := os.Remove(target); err != nil {
		return "", err
	}
	return "deleted backup " + filepath.Base(target), nil
}

func (c *ActionController) RestoreBackupWithDialog(ctx context.Context) (string, error) {
	backupPath, err := c.dialogs.SelectBackupFile(ctx)
	if err != nil {
		return "", err
	}
	targetDir, err := c.dialogs.SelectRestoreDirectory(ctx)
	if err != nil {
		return "", err
	}
	return c.RestoreBackup(ctx, backupPath, targetDir, false)
}

func (c *ActionController) RestoreBackup(ctx context.Context, backupPath, targetDir string, force bool) (string, error) {
	backupPath = strings.TrimSpace(backupPath)
	targetDir = strings.TrimSpace(targetDir)
	if backupPath == "" || targetDir == "" {
		return "", ErrDialogCanceled
	}
	manifest, err := backup.RestoreBackup(ctx, backupPath, targetDir, force)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("restored backup to %s (%d documents)", targetDir, manifest.DocumentCount), nil
}

func (c *ActionController) MigrateDataDirectoryWithDialog(ctx context.Context) (string, error) {
	targetDir, err := c.dialogs.SelectDataDirectoryTarget(ctx)
	if err != nil {
		return "", err
	}
	sourceDir, err := filepath.Abs(dataDir(c.cfg))
	if err != nil {
		return "", err
	}
	targetAbs, err := filepath.Abs(strings.TrimSpace(targetDir))
	if err != nil {
		return "", err
	}
	ok, err := c.dialogs.ConfirmDataDirectoryMove(ctx, sourceDir, targetAbs)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", ErrDialogCanceled
	}
	return c.MigrateDataDirectory(ctx, targetAbs)
}

func (c *ActionController) RunDoctor(ctx context.Context) (doctor.HealthReport, string, error) {
	ws, closeDB, err := c.openWorkspace(ctx)
	if err != nil {
		return doctor.HealthReport{}, "", err
	}
	defer closeDB()

	concurrency, err := store.GetDoctorMaxConcurrency(ctx, ws.db)
	if err != nil {
		return doctor.HealthReport{}, "", err
	}
	report, err := doctor.NewDiagnosticEngine(ws.db, dataDir(c.cfg)).RunDiagnostics(ctx, doctor.DoctorOptions{
		QuickScan:      true,
		MaxConcurrency: concurrency,
	})
	if err != nil {
		return doctor.HealthReport{}, "", err
	}
	return report, fmt.Sprintf("quick scan checked %d documents and found %d findings", report.CheckedDocs, len(report.Issues)), nil
}

func (c *ActionController) UpdateActiveWorkers(ctx context.Context, count int) (string, error) {
	if count < 1 {
		count = 1
	}
	if count > 32 {
		count = 32
	}
	ws, closeDB, err := c.openWorkspace(ctx)
	if err != nil {
		return "", err
	}
	defer closeDB()
	if err := store.UpdateSetting(ctx, ws.db, store.SettingActiveWorkers, strconv.Itoa(count)); err != nil {
		return "", err
	}
	return fmt.Sprintf("active workers set to %d", count), nil
}

func (c *ActionController) UpdateDoctorMaxConcurrency(ctx context.Context, count int) (string, error) {
	if count < 1 {
		count = 1
	}
	if count > 64 {
		count = 64
	}
	ws, closeDB, err := c.openWorkspace(ctx)
	if err != nil {
		return "", err
	}
	defer closeDB()
	if err := store.UpdateSetting(ctx, ws.db, store.SettingDoctorMaxConcurrency, strconv.Itoa(count)); err != nil {
		return "", err
	}
	return fmt.Sprintf("doctor concurrency set to %d", count), nil
}

func (c *ActionController) OpenDataDirectory(ctx context.Context) (string, error) {
	return c.openDirectory(ctx, dataDir(c.cfg), "data directory")
}

func (c *ActionController) OpenBackupDirectory(ctx context.Context) (string, error) {
	path := filepath.Join(dataDir(c.cfg), "backups")
	return c.openDirectory(ctx, path, "backup directory")
}

func (c *ActionController) OpenTempDirectory(ctx context.Context) (string, error) {
	path := filepath.Join(dataDir(c.cfg), "tmp")
	return c.openDirectory(ctx, path, "temporary directory")
}

func (c *ActionController) OpenExternal(ctx context.Context, url string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	url = strings.TrimSpace(url)
	if url == "" {
		return "", fmt.Errorf("external URL is required")
	}
	if !strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "http://") {
		return "", fmt.Errorf("unsupported external URL: %s", url)
	}
	if err := c.opener.Open(url); err != nil {
		return "", err
	}
	return "opened " + url, nil
}

func (c *ActionController) MigrateDataDirectory(ctx context.Context, targetDir string) (string, error) {
	sourceDir, err := filepath.Abs(dataDir(c.cfg))
	if err != nil {
		return "", err
	}
	targetDir = strings.TrimSpace(targetDir)
	if targetDir == "" {
		return "", ErrDialogCanceled
	}
	targetDir, err = filepath.Abs(targetDir)
	if err != nil {
		return "", err
	}
	if sourceDir == targetDir {
		return "data directory unchanged", nil
	}
	if pathInside(sourceDir, targetDir) {
		return "", fmt.Errorf("target data directory cannot be inside the current data directory")
	}
	if err := ensureEmptyTargetDir(targetDir); err != nil {
		return "", err
	}
	if err := copyDirectoryVerified(ctx, sourceDir, targetDir); err != nil {
		_ = os.RemoveAll(targetDir)
		return "", err
	}
	if err := os.RemoveAll(sourceDir); err != nil {
		return "", fmt.Errorf("copied data directory to %s but could not remove old directory: %w", targetDir, err)
	}
	c.cfg.DataDir = targetDir
	return "moved data directory to " + targetDir, nil
}

func (c *ActionController) openDirectory(ctx context.Context, path, label string) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	default:
	}
	if err := os.MkdirAll(path, 0o755); err != nil {
		return "", err
	}
	if err := c.opener.Open(path); err != nil {
		return "", err
	}
	return "opened " + label, nil
}

func (c *ActionController) SaveBoardNode(ctx context.Context, node document.BoardNode) (string, error) {
	if node.DocumentID <= 0 {
		return "", ErrNoSelection
	}
	if node.BoardName == "" {
		node.BoardName = defaultBoardName
	}
	ws, closeDB, err := c.openWorkspace(ctx)
	if err != nil {
		return "", err
	}
	defer closeDB()
	if err := ws.docRepo.SaveBoardNode(ctx, node); err != nil {
		return "", err
	}
	return fmt.Sprintf("saved board position for document %d", node.DocumentID), nil
}

func (c *ActionController) openWorkspace(ctx context.Context) (*workspace, func(), error) {
	database, err := store.Open(ctx, store.Config{
		DataDir: dataDir(c.cfg),
		File:    "koru.db",
	})
	if err != nil {
		return nil, nil, err
	}

	docRepo := documents.New(database)
	tagRepo := tags.New(database)
	searchIndex := search.NewSQLiteIndex(database)
	jobsRepo := jobs.New(database)
	storage := blob.NewStorage(dataDir(c.cfg))

	return &workspace{
			db:         database,
			docRepo:    docRepo,
			jobsRepo:   jobsRepo,
			tagService: document.NewTagService(tagRepo, docRepo),
			search:     searchIndex,
			service:    document.NewService(&storage, docRepo, nil, searchIndex, jobsRepo),
		}, func() {
			_ = database.Close()
		}, nil
}

func updateIndexedTags(ctx context.Context, tagService *document.TagService, index *search.SQLiteIndex, documentID int64) error {
	tags, err := tagService.ListDocumentTags(ctx, documentID)
	if err != nil {
		return err
	}

	names := make([]string, 0, len(tags))
	for _, tag := range tags {
		names = append(names, tag.Name)
	}
	return index.UpdateTags(ctx, documentID, strings.Join(names, " "))
}

func cleanPaths(paths []string) []string {
	out := make([]string, 0, len(paths))
	for _, path := range paths {
		path = strings.TrimSpace(path)
		if path != "" {
			out = append(out, path)
		}
	}
	return out
}

func dataDir(cfg Config) string {
	if strings.TrimSpace(cfg.DataDir) == "" {
		return ".koru"
	}
	return cfg.DataDir
}

func ensureEmptyTargetDir(path string) error {
	entries, err := os.ReadDir(path)
	if err == nil {
		if len(entries) > 0 {
			return fmt.Errorf("target data directory must be empty: %s", path)
		}
		return nil
	}
	if os.IsNotExist(err) {
		return os.MkdirAll(path, 0o755)
	}
	return err
}

func copyDirectoryVerified(ctx context.Context, sourceDir, targetDir string) error {
	return filepath.WalkDir(sourceDir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		rel, err := filepath.Rel(sourceDir, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		targetPath := filepath.Join(targetDir, rel)
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return os.MkdirAll(targetPath, info.Mode().Perm())
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("cannot migrate non-regular file: %s", path)
		}
		sourceHash, targetHash, err := copyFileVerified(path, targetPath, info.Mode().Perm())
		if err != nil {
			return err
		}
		if sourceHash != targetHash {
			return fmt.Errorf("sha256 mismatch after copying %s", rel)
		}
		return nil
	})
}

func copyFileVerified(sourcePath, targetPath string, mode os.FileMode) (string, string, error) {
	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return "", "", err
	}
	in, err := os.Open(sourcePath)
	if err != nil {
		return "", "", err
	}
	defer in.Close()
	sourceHash := sha256.New()
	out, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return "", "", err
	}
	if _, err := io.Copy(out, io.TeeReader(in, sourceHash)); err != nil {
		_ = out.Close()
		return "", "", err
	}
	if err := out.Close(); err != nil {
		return "", "", err
	}
	targetHash, err := hashFile(targetPath)
	if err != nil {
		return "", "", err
	}
	return hex.EncodeToString(sourceHash.Sum(nil)), targetHash, nil
}

func hashFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	h := sha256.New()
	if _, err := io.Copy(h, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func pathInside(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	if err != nil || rel == "." {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}

type PlatformOpener struct{}

func (PlatformOpener) Open(path string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", path)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
