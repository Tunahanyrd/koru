package app

import (
	"context"
	"errors"
	"flag"
	"fmt"

	"koru/internal/backup"
	"koru/internal/store"
)

func runBackup(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: koru backup create <path> [--mode archive|local]\n       koru backup restore <backup-path> <target-data-dir> [--force]")
	}

	switch args[0] {
	case "create":
		return runBackupCreate(args[1:])
	case "restore":
		return runBackupRestore(args[1:])
	default:
		return fmt.Errorf("unknown backup command: %s", args[0])
	}
}

func runBackupCreate(args []string) error {
	flags := flag.NewFlagSet("backup create", flag.ContinueOnError)
	dataDir := flags.String("data-dir", ".koru", "koru data directory")
	mode := flags.String("mode", string(backup.BackupModeArchive), "backup mode: archive or local")
	appVersion := flags.String("app-version", Name, "application version to write to manifest")
	schemaVersion := flags.String("schema-version", "v1", "schema version to write to manifest")

	if err := flags.Parse(normalizeFlagArgs(flags, args)); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return errors.New("usage: koru backup create <path> [--mode archive|local]")
	}

	backupMode := backup.BackupMode(*mode)
	switch backupMode {
	case backup.BackupModeArchive, backup.BackupModeLocal:
	default:
		return fmt.Errorf("invalid backup mode %q: expected archive or local", *mode)
	}

	ctx := context.Background()
	database, err := store.Open(ctx, store.Config{
		DataDir: *dataDir,
		File:    "koru.db",
	})
	if err != nil {
		return err
	}
	defer database.Close()

	manifest, err := backup.CreateBackup(ctx, database, *dataDir, flags.Arg(0), backupMode, *appVersion, *schemaVersion)
	if err != nil {
		return err
	}

	fmt.Printf("backup created: %s\n", flags.Arg(0))
	fmt.Printf("documents: %d\n", manifest.DocumentCount)
	fmt.Printf("size: %d bytes\n", manifest.TotalSize)
	return nil
}

func runBackupRestore(args []string) error {
	flags := flag.NewFlagSet("backup restore", flag.ContinueOnError)
	force := flags.Bool("force", false, "replace a non-empty target directory")

	if err := flags.Parse(normalizeFlagArgs(flags, args)); err != nil {
		return err
	}
	if flags.NArg() != 2 {
		return errors.New("usage: koru backup restore <backup-path> <target-data-dir> [--force]")
	}

	manifest, err := backup.RestoreBackup(context.Background(), flags.Arg(0), flags.Arg(1), *force)
	if err != nil {
		return err
	}

	fmt.Printf("backup restored: %s\n", flags.Arg(1))
	fmt.Printf("documents: %d\n", manifest.DocumentCount)
	fmt.Printf("created_at: %s\n", manifest.CreatedAt.Format("2006-01-02T15:04:05Z07:00"))
	return nil
}
