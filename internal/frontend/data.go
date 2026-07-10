package frontend

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"koru/internal/blob"
	"koru/internal/doctor"
	"koru/internal/document"
	"koru/internal/store"
	"koru/internal/store/documents"
	"koru/internal/store/jobs"
	"koru/internal/store/tags"
	"koru/internal/zstdutil"
)

const defaultBoardName = "main"

type Config struct {
	DataDir        string
	Version        string
	Dialogs        DialogService
	Explorer       FileExplorer
	Opener         FileOpener
	Now            func() time.Time
	ClientChrome   bool
	OnWindowClosed func(error)
}

type FileExplorer interface {
	ChooseFile(extensions ...string) (io.ReadCloser, error)
	ChooseFiles(extensions ...string) ([]io.ReadCloser, error)
	CreateFile(name string) (io.WriteCloser, error)
}

type Snapshot struct {
	DataDir  string
	LoadedAt time.Time

	Documents []DocumentCard
	Trash     []DocumentCard
	Tags      []document.Tag
	Graph     document.Graph
	Jobs      []jobs.Job
	Backups   []BackupEntry
	Health    doctor.HealthReport
	Settings  RuntimeSettings
}

type DocumentCard struct {
	Document      document.Document
	Tags          []string
	Node          document.BoardNode
	StoredObject  blob.StoredObject
	OCRPreview    string
	SearchPreview string
}

type BackupEntry struct {
	Name    string
	Path    string
	Size    int64
	ModTime time.Time
}

type RuntimeSettings struct {
	ActiveWorkers        int
	DoctorMaxConcurrency int
}

func LoadSnapshot(ctx context.Context, cfg Config) (Snapshot, error) {
	dataDir := cfg.DataDir
	if strings.TrimSpace(dataDir) == "" {
		dataDir = ".koru"
	}

	db, err := store.Open(ctx, store.Config{DataDir: dataDir, File: "koru.db"})
	if err != nil {
		return Snapshot{}, err
	}
	defer db.Close()

	docRepo := documents.New(db)
	tagRepo := tags.New(db)

	docEntries, err := docRepo.ListWithTags(ctx, document.ListFilter{
		Limit:          200,
		IncludeDeleted: false,
	})
	if err != nil {
		return Snapshot{}, err
	}
	trashEntries, err := docRepo.ListWithTags(ctx, document.ListFilter{
		Limit:       200,
		OnlyDeleted: true,
	})
	if err != nil {
		return Snapshot{}, err
	}

	boardNodes, err := docRepo.ListBoardNodes(ctx, defaultBoardName)
	if err != nil {
		return Snapshot{}, err
	}
	nodesByDoc := make(map[int64]document.BoardNode, len(boardNodes))
	for _, node := range boardNodes {
		nodesByDoc[node.DocumentID] = node
	}

	cards, err := loadDocumentCards(ctx, dataDir, db, docRepo, nodesByDoc, docEntries)
	if err != nil {
		return Snapshot{}, err
	}
	trashCards, err := loadDocumentCards(ctx, dataDir, db, docRepo, nodesByDoc, trashEntries)
	if err != nil {
		return Snapshot{}, err
	}

	allTags, err := tagRepo.ListTags(ctx)
	if err != nil {
		return Snapshot{}, err
	}

	graph, err := docRepo.Graph(ctx)
	if err != nil {
		return Snapshot{}, err
	}

	allJobs, err := listJobs(ctx, db)
	if err != nil {
		return Snapshot{}, err
	}

	backups, err := listBackups(dataDir)
	if err != nil {
		return Snapshot{}, err
	}

	activeWorkers, err := store.GetActiveWorkers(ctx, db)
	if err != nil {
		return Snapshot{}, err
	}
	doctorConcurrency, err := store.GetDoctorMaxConcurrency(ctx, db)
	if err != nil {
		return Snapshot{}, err
	}

	health, err := doctor.NewDiagnosticEngine(db, dataDir).RunDiagnostics(ctx, doctor.DoctorOptions{
		QuickScan:      true,
		MaxConcurrency: doctorConcurrency,
	})
	if err != nil {
		return Snapshot{}, err
	}

	return Snapshot{
		DataDir:   dataDir,
		LoadedAt:  time.Now().UTC(),
		Documents: cards,
		Trash:     trashCards,
		Tags:      allTags,
		Graph:     graph,
		Jobs:      allJobs,
		Backups:   backups,
		Health:    health,
		Settings: RuntimeSettings{
			ActiveWorkers:        activeWorkers,
			DoctorMaxConcurrency: doctorConcurrency,
		},
	}, nil
}

func loadDocumentCards(ctx context.Context, dataDir string, db *sql.DB, repo *documents.DocumentRepository, nodesByDoc map[int64]document.BoardNode, entries []documents.DocumentListEntry) ([]DocumentCard, error) {
	cards := make([]DocumentCard, 0, len(entries))
	for _, entry := range entries {
		_, storedObject, err := repo.GetWithStoredObject(ctx, entry.Document.ID)
		if err != nil {
			return nil, err
		}
		ocrPreview, err := readOCRPreview(ctx, dataDir, repo, entry.Document.ID)
		if err != nil {
			return nil, err
		}
		searchPreview, err := readSearchPreview(ctx, db, entry.Document.ID)
		if err != nil {
			return nil, err
		}
		cards = append(cards, DocumentCard{
			Document:      entry.Document,
			Tags:          splitTags(entry.Tags),
			Node:          nodesByDoc[entry.Document.ID],
			StoredObject:  storedObject,
			OCRPreview:    ocrPreview,
			SearchPreview: searchPreview,
		})
	}
	return cards, nil
}

func readOCRPreview(ctx context.Context, dataDir string, repo document.Repository, documentID int64) (string, error) {
	derived, err := repo.GetDerivedBlob(ctx, documentID, document.DerivedOCRText)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", err
	}

	data, err := os.ReadFile(filepath.Join(dataDir, derived.RelativePath))
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", nil
	}
	text, err := zstdutil.Decompress(data)
	if err != nil {
		return "", nil
	}
	return previewText(string(text), 1200), nil
}

func readSearchPreview(ctx context.Context, db *sql.DB, documentID int64) (string, error) {
	var textContent sql.NullString
	err := db.QueryRowContext(ctx, `
		SELECT text_content
		FROM document_fts
		WHERE rowid = ?
	`, documentID).Scan(&textContent)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	if !textContent.Valid {
		return "", nil
	}
	return previewText(textContent.String, 900), nil
}

func previewText(value string, limit int) string {
	value = strings.Join(strings.Fields(value), " ")
	if limit <= 0 || len(value) <= limit {
		return value
	}
	return value[:limit-1] + "..."
}

func splitTags(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func listJobs(ctx context.Context, db *sql.DB) ([]jobs.Job, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, document_id, kind, status, attempts, last_error, created_at, updated_at
		FROM jobs
		ORDER BY updated_at DESC, id DESC
		LIMIT 100
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []jobs.Job
	for rows.Next() {
		var (
			j          jobs.Job
			kindStr    string
			statusStr  string
			lastErr    sql.NullString
			createdStr string
			updatedStr string
		)
		if err := rows.Scan(&j.ID, &j.DocumentID, &kindStr, &statusStr, &j.Attempts, &lastErr, &createdStr, &updatedStr); err != nil {
			return nil, err
		}
		j.Kind = jobs.JobKind(kindStr)
		j.Status = jobs.JobStatus(statusStr)
		if lastErr.Valid {
			j.LastError = lastErr.String
		}
		j.CreatedAt, _ = store.ParseDBTime(createdStr)
		j.UpdatedAt, _ = store.ParseDBTime(updatedStr)
		out = append(out, j)
	}

	return out, rows.Err()
}

func listBackups(dataDir string) ([]BackupEntry, error) {
	backupDir := filepath.Join(dataDir, "backups")
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	backups := make([]BackupEntry, 0, len(entries))
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		if info.IsDir() || strings.HasSuffix(entry.Name(), ".tar.gz") {
			backups = append(backups, BackupEntry{
				Name:    entry.Name(),
				Path:    filepath.Join(backupDir, entry.Name()),
				Size:    info.Size(),
				ModTime: info.ModTime(),
			})
		}
	}

	sort.Slice(backups, func(i, j int) bool {
		return backups[i].ModTime.After(backups[j].ModTime)
	})

	return backups, nil
}
