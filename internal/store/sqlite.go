package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

var SQLitePragmas = fmt.Sprintf(`
PRAGMA foreign_keys = ON;
PRAGMA journal_mode = WAL;
PRAGMA busy_timeout = %d;
`, int((5 * time.Second).Milliseconds()))

type Config struct {
	DataDir string
	File    string
}

func Open(ctx context.Context, config Config) (*sql.DB, error) {
	dataDir := config.DataDir
	if dataDir == "" {
		dataDir = "."
	}

	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}

	file := config.File
	if file == "" {
		file = "database.sql"
	}

	path := file
	if !filepath.IsAbs(path) {
		path = filepath.Join(dataDir, file)
	}

	database, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	database.SetMaxOpenConns(1)
	database.SetMaxIdleConns(1)
	database.SetConnMaxLifetime(0)

	if err := initialize(ctx, database); err != nil {
		_ = database.Close()
		return nil, err
	}

	return database, nil
}

func initialize(ctx context.Context, database *sql.DB) error {
	if err := database.PingContext(ctx); err != nil {
		return fmt.Errorf("ping sqlite: %w", err)
	}

	if _, err := database.ExecContext(ctx, SQLitePragmas); err != nil {
		return fmt.Errorf("apply sqlite pragmas: %w", err)
	}

	if _, err := database.ExecContext(ctx, InitialSchema); err != nil {
		return fmt.Errorf("apply sqlite schema: %w", err)
	}

	timeStr := FormatDBTime(time.Now().UTC())
	if _, err := database.ExecContext(ctx, `
		INSERT OR IGNORE INTO settings (key, value, created_at, updated_at)
		VALUES
			(?, ?, ?, ?),
			(?, ?, ?, ?);
	`,
		SettingActiveWorkers, fmt.Sprint(DefaultActiveWorkers), timeStr, timeStr,
		SettingDoctorMaxConcurrency, fmt.Sprint(DefaultDoctorMaxConcurrency), timeStr, timeStr,
	); err != nil {
		return fmt.Errorf("initialize settings: %w", err)
	}

	return nil
}

func Remove(config Config) error {
	dataDir := config.DataDir
	if dataDir == "" {
		dataDir = "."
	}

	file := config.File
	if file == "" {
		file = "database.sql"
	}

	path := file
	if !filepath.IsAbs(path) {
		path = filepath.Join(dataDir, file)
	}

	for _, suffix := range []string{"", "-wal", "-shm"} {
		if err := os.Remove(path + suffix); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("remove sqlite file %s: %w", path+suffix, err)
		}
	}
	return nil
}
