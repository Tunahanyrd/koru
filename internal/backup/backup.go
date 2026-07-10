package backup

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type BackupMode string

const (
	BackupModeArchive BackupMode = "archive"
	BackupModeLocal   BackupMode = "local"
)

type Manifest struct {
	KoruVersion   string    `json:"koru_version"`
	SchemaVersion string    `json:"schema_version"`
	CreatedAt     time.Time `json:"created_at"`
	DocumentCount int       `json:"document_count"`
	TotalSize     int64     `json:"total_size_bytes"`
}

var (
	ErrRestoreDestinationNotEmpty = errors.New("restore destination directory is not empty")
	ErrManifestNotFound           = errors.New("backup manifest.json not found")
	ErrBackupDestinationConflict  = errors.New("backup destination overlaps live Koru data")
)

func CreateBackup(ctx context.Context, db *sql.DB, dataDir, destPath string, mode BackupMode, appVersion, schemaVersion string) (Manifest, error) {
	var m Manifest
	if err := validateBackupDestination(dataDir, destPath, mode); err != nil {
		return m, err
	}
	m.KoruVersion = appVersion
	m.SchemaVersion = schemaVersion
	m.CreatedAt = time.Now().UTC()

	err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM documents").Scan(&m.DocumentCount)
	if err != nil {
		return m, fmt.Errorf("count active documents: %w", err)
	}

	m.TotalSize, err = dirSize(dataDir)
	if err != nil && !os.IsNotExist(err) {
		return m, fmt.Errorf("calculate storage size: %w", err)
	}

	tempDB := filepath.Join(os.TempDir(), fmt.Sprintf("koru_backup_%d.db", time.Now().UnixNano()))
	defer os.Remove(tempDB)

	escapedTempDB := strings.ReplaceAll(tempDB, "'", "''")
	_, err = db.ExecContext(ctx, fmt.Sprintf("VACUUM INTO '%s';", escapedTempDB))
	if err != nil {
		return m, fmt.Errorf("hot backup database: %w", err)
	}

	switch mode {
	case BackupModeArchive:
		err = createTarGz(tempDB, dataDir, destPath, m)
	case BackupModeLocal:
		err = createLocalClone(tempDB, dataDir, destPath, m)
	default:
		err = fmt.Errorf("unsupported backup mode: %s", mode)
	}

	if err != nil {
		return m, err
	}

	return m, nil
}

func validateBackupDestination(dataDir, destPath string, mode BackupMode) error {
	if mode != BackupModeArchive && mode != BackupModeLocal {
		return nil
	}

	liveRoot, err := canonicalPath(dataDir)
	if err != nil {
		return fmt.Errorf("resolve live data directory: %w", err)
	}
	destination, err := canonicalPath(destPath)
	if err != nil {
		return fmt.Errorf("resolve backup destination: %w", err)
	}

	conflicts := destination == liveRoot
	for _, relativePath := range []string{"koru.db", "koru.db-wal", "koru.db-shm", "koru.db-journal", "blobs", "derived"} {
		protectedPath, err := canonicalPath(filepath.Join(liveRoot, relativePath))
		if err != nil {
			return fmt.Errorf("resolve protected live path %s: %w", relativePath, err)
		}
		if pathWithin(protectedPath, destination) {
			conflicts = true
			break
		}
	}
	if mode == BackupModeLocal && pathWithin(destination, liveRoot) {
		// A local clone must not be an ancestor of the live vault: its blobs/
		// and koru.db names could otherwise alias live source paths.
		conflicts = true
	}
	if conflicts {
		return fmt.Errorf("%w: %s", ErrBackupDestinationConflict, destPath)
	}
	return nil
}

func canonicalPath(name string) (string, error) {
	abs, err := filepath.Abs(name)
	if err != nil {
		return "", err
	}
	abs = filepath.Clean(abs)
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return filepath.Clean(resolved), nil
	} else if !os.IsNotExist(err) {
		return "", err
	}

	// Resolve symlinks in the longest existing ancestor as destinations
	// commonly do not exist yet.
	probe := abs
	var missing []string
	for {
		parent := filepath.Dir(probe)
		if parent == probe {
			return abs, nil
		}
		missing = append(missing, filepath.Base(probe))
		probe = parent
		resolved, err := filepath.EvalSymlinks(probe)
		if err == nil {
			for i := len(missing) - 1; i >= 0; i-- {
				resolved = filepath.Join(resolved, missing[i])
			}
			return filepath.Clean(resolved), nil
		}
		if !os.IsNotExist(err) {
			return "", err
		}
	}
}

func pathWithin(root, candidate string) bool {
	return pathWithinCase(root, candidate, runtime.GOOS == "windows")
}

func pathWithinCase(root, candidate string, caseInsensitive bool) bool {
	root = filepath.Clean(root)
	candidate = filepath.Clean(candidate)
	if caseInsensitive {
		root = strings.ToLower(root)
		candidate = strings.ToLower(candidate)
	}
	rel, err := filepath.Rel(root, candidate)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)))
}

func ReadBackupManifest(backupPath string) (Manifest, error) {
	var m Manifest

	info, err := os.Stat(backupPath)
	if err != nil {
		return m, err
	}

	if info.IsDir() {
		f, err := os.Open(filepath.Join(backupPath, "manifest.json"))
		if err != nil {
			if os.IsNotExist(err) {
				return m, ErrManifestNotFound
			}
			return m, err
		}
		defer f.Close()
		err = json.NewDecoder(f).Decode(&m)
		return m, err
	}

	f, err := os.Open(backupPath)
	if err != nil {
		return m, err
	}
	defer f.Close()

	gr, err := gzip.NewReader(f)
	if err != nil {
		return m, err
	}
	defer gr.Close()

	tr := tar.NewReader(gr)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return m, err
		}

		if filepath.Clean(hdr.Name) == "manifest.json" {
			err = json.NewDecoder(tr).Decode(&m)
			return m, err
		}
	}

	return m, ErrManifestNotFound
}

func RestoreBackup(ctx context.Context, backupPath, targetDataDir string, force bool) (Manifest, error) {
	m, err := ReadBackupManifest(backupPath)
	if err != nil {
		return m, fmt.Errorf("read manifest: %w", err)
	}

	if !force {
		empty, err := isDirEmpty(targetDataDir)
		if err != nil && !os.IsNotExist(err) {
			return m, err
		}
		if !empty {
			return m, ErrRestoreDestinationNotEmpty
		}
	}

	info, err := os.Stat(backupPath)
	if err != nil {
		return m, err
	}

	// Create temp restore directory next to the target directory to ensure same filesystem (for atomic rename)
	targetDataDirClean := filepath.Clean(targetDataDir)
	parentDir := filepath.Dir(targetDataDirClean)
	if err := os.MkdirAll(parentDir, 0755); err != nil {
		return m, err
	}

	tempRestoreDir := filepath.Join(parentDir, fmt.Sprintf(".koru_restore_%d", time.Now().UnixNano()))
	if err := os.MkdirAll(tempRestoreDir, 0755); err != nil {
		return m, err
	}
	defer os.RemoveAll(tempRestoreDir)

	// Restore backup files into the temp directory
	if info.IsDir() {
		err = restoreFromLocal(backupPath, tempRestoreDir)
	} else {
		err = restoreFromTarGz(backupPath, tempRestoreDir)
	}
	if err != nil {
		return m, err
	}

	if err := ValidateRestoredBackup(tempRestoreDir); err != nil {
		return m, err
	}

	// Atomic Swap Workflow:
	targetExists := false
	if _, err := os.Stat(targetDataDirClean); err == nil {
		targetExists = true
	}

	var oldBackupDir string
	if targetExists {
		oldBackupDir = filepath.Join(parentDir, fmt.Sprintf(".koru_old_%d", time.Now().UnixNano()))
		if err := os.Rename(targetDataDirClean, oldBackupDir); err != nil {
			return m, fmt.Errorf("failed to move existing data dir aside: %w", err)
		}
		defer os.RemoveAll(oldBackupDir)
	}

	// Swap restored directory into place
	if err := os.Rename(tempRestoreDir, targetDataDirClean); err != nil {
		if targetExists {
			_ = os.Rename(oldBackupDir, targetDataDirClean)
		}
		return m, fmt.Errorf("failed to swap restored directory: %w", err)
	}

	return m, nil
}

func ValidateRestoredBackup(restoredDataDir string) error {
	if _, err := os.Stat(filepath.Join(restoredDataDir, "koru.db")); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("restored backup validation failed: missing database file")
		}
		return fmt.Errorf("restored backup validation failed: %w", err)
	}
	return nil
}

func createTarGz(tempDBPath, dataDir, archivePath string, m Manifest) (err error) {
	archiveDir := filepath.Dir(archivePath)
	staged, err := os.CreateTemp(archiveDir, "."+filepath.Base(archivePath)+".koru-backup-*")
	if err != nil {
		return err
	}
	defer func() {
		_ = staged.Close()
		_ = os.Remove(staged.Name())
	}()
	if err := staged.Chmod(0o644); err != nil {
		return err
	}
	if err := writeTarGz(staged, tempDBPath, dataDir, m); err != nil {
		return err
	}
	if err := staged.Sync(); err != nil {
		return err
	}
	if err := staged.Close(); err != nil {
		return err
	}
	if err := replaceArchiveFile(staged.Name(), archivePath); err != nil {
		return err
	}
	return nil
}

func writeTarGz(output io.Writer, tempDBPath, dataDir string, m Manifest) (err error) {
	gr := gzip.NewWriter(output)
	defer func() {
		if closeErr := gr.Close(); err == nil && closeErr != nil {
			err = closeErr
		}
	}()

	tr := tar.NewWriter(gr)
	defer func() {
		if closeErr := tr.Close(); err == nil && closeErr != nil {
			err = closeErr
		}
	}()

	mBytes, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	err = tr.WriteHeader(&tar.Header{
		Name:    "manifest.json",
		Mode:    0644,
		Size:    int64(len(mBytes)),
		ModTime: m.CreatedAt,
	})
	if err != nil {
		return err
	}
	if _, err := tr.Write(mBytes); err != nil {
		return err
	}

	dbInfo, err := os.Stat(tempDBPath)
	if err != nil {
		return err
	}
	err = tr.WriteHeader(&tar.Header{
		Name:    "koru.db",
		Mode:    0644,
		Size:    dbInfo.Size(),
		ModTime: dbInfo.ModTime(),
	})
	if err != nil {
		return err
	}
	dbFile, err := os.Open(tempDBPath)
	if err != nil {
		return err
	}
	defer dbFile.Close()
	if _, err := io.Copy(tr, dbFile); err != nil {
		return err
	}

	// TODO: archive only paths referenced by the DB snapshot to tighten backup consistency.
	for _, folder := range []string{"blobs", "derived"} {
		srcDir := filepath.Join(dataDir, folder)
		if _, err := os.Stat(srcDir); os.IsNotExist(err) {
			continue
		}

		err = filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}

			relPath, err := filepath.Rel(dataDir, path)
			if err != nil {
				return err
			}

			header, err := tar.FileInfoHeader(info, info.Name())
			if err != nil {
				return err
			}
			header.Name = relPath

			if err := tr.WriteHeader(header); err != nil {
				return err
			}

			if info.IsDir() {
				return nil
			}

			file, err := os.Open(path)
			if err != nil {
				return err
			}

			_, copyErr := io.Copy(tr, file)
			closeErr := file.Close()
			if copyErr != nil {
				return copyErr
			}
			return closeErr
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func restoreFromTarGz(archivePath, targetDataDir string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()

	gr, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gr.Close()

	tr := tar.NewReader(gr)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		targetPath, err := safeArchiveTargetPath(targetDataDir, hdr.Name)
		if err != nil {
			return err
		}

		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(targetPath, 0755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
				return err
			}
			outFile, err := os.OpenFile(targetPath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, hdr.FileInfo().Mode())
			if err != nil {
				return err
			}
			if _, err := io.Copy(outFile, tr); err != nil {
				outFile.Close()
				return err
			}
			if err := outFile.Close(); err != nil {
				return err
			}
		}
	}

	return nil
}

func safeArchiveTargetPath(rootDir, entryName string) (string, error) {
	cleanEntry := filepath.Clean(entryName)
	if cleanEntry == "." || filepath.IsAbs(cleanEntry) {
		return "", fmt.Errorf("malicious backup entry detected (path traversal): %s", entryName)
	}

	root := filepath.Clean(rootDir)
	target := filepath.Join(root, cleanEntry)
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("malicious backup entry detected (path traversal): %s", entryName)
	}

	return target, nil
}

func createLocalClone(tempDBPath, srcDataDir, destDir string, m Manifest) error {
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return err
	}

	mBytes, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(destDir, "manifest.json"), mBytes, 0644); err != nil {
		return err
	}

	if err := copyFile(tempDBPath, filepath.Join(destDir, "koru.db")); err != nil {
		return err
	}

	for _, folder := range []string{"blobs", "derived"} {
		srcFolder := filepath.Join(srcDataDir, folder)
		if _, err := os.Stat(srcFolder); os.IsNotExist(err) {
			continue
		}

		destFolder := filepath.Join(destDir, folder)
		err = filepath.Walk(srcFolder, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}

			rel, err := filepath.Rel(srcFolder, path)
			if err != nil {
				return err
			}

			target := filepath.Join(destFolder, rel)
			if info.IsDir() {
				return os.MkdirAll(target, 0755)
			}

			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return err
			}

			if err := os.Link(path, target); err != nil {
				return copyFile(path, target)
			}

			return nil
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func restoreFromLocal(backupDir, targetDataDir string) error {
	if err := copyFile(filepath.Join(backupDir, "koru.db"), filepath.Join(targetDataDir, "koru.db")); err != nil {
		return err
	}

	for _, folder := range []string{"blobs", "derived"} {
		srcFolder := filepath.Join(backupDir, folder)
		if _, err := os.Stat(srcFolder); os.IsNotExist(err) {
			continue
		}

		destFolder := filepath.Join(targetDataDir, folder)
		err := filepath.Walk(srcFolder, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}

			rel, err := filepath.Rel(srcFolder, path)
			if err != nil {
				return err
			}

			target := filepath.Join(destFolder, rel)
			if info.IsDir() {
				return os.MkdirAll(target, 0755)
			}

			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return err
			}

			if err := os.Link(path, target); err != nil {
				return copyFile(path, target)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}

	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}

	if err := out.Sync(); err != nil {
		out.Close()
		return err
	}

	return out.Close()
}

func dirSize(path string) (int64, error) {
	var size int64
	err := filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	return size, err
}

func isDirEmpty(name string) (bool, error) {
	f, err := os.Open(name)
	if err != nil {
		return true, err
	}
	defer f.Close()

	_, err = f.Readdirnames(1)
	if err == io.EOF {
		return true, nil
	}
	return false, err
}
