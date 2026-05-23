package app

import (
	"context"
	"errors"
	"flag"
	"fmt"

	"koru/internal/blob"
	"koru/internal/document"
	"koru/internal/search"
	"koru/internal/store"
	"koru/internal/store/documents"
	"koru/internal/store/jobs"
)

func runImport(args []string) error {
	flags := flag.NewFlagSet("import", flag.ContinueOnError)
	dataDir := flags.String("data-dir", ".koru", "koru data directory")
	compression := flags.String("compression", "auto", "compression: auto, none, or zstd")
	level := flags.Int("compression-level", 3, "compression level")

	if err := flags.Parse(normalizeFlagArgs(flags, args)); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return errors.New("usage: koru import [flags] <path>")
	}

	compressionMode, err := parseCompressionFlag(*compression)
	if err != nil {
		return err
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

	storage := blob.NewStorage(*dataDir)
	repo := documents.New(database)
	searchIndex := search.NewSQLiteIndex(database)
	jobsRepo := jobs.New(database)
	service := document.NewService(&storage, repo, nil, searchIndex, jobsRepo)

	result, err := service.Import(ctx, document.ImportRequest{
		Path:             flags.Arg(0),
		Compression:      compressionMode,
		CompressionLevel: *level,
		Encryption:       blob.EncryptionNone,
	})
	if err != nil {
		return err
	}

	fmt.Printf("imported document %d\n", result.Document.ID)
	fmt.Printf("blob %s\n", result.Blob.SourceSHA256)
	return nil
}

func parseCompressionFlag(value string) (blob.Compression, error) {
	switch blob.Compression(value) {
	case blob.CompressionAuto, blob.CompressionNone, blob.CompressionZstd:
		return blob.Compression(value), nil
	default:
		if value == "level" {
			return "", fmt.Errorf("invalid compression %q: did you mean --compression-level?", value)
		}

		return "", fmt.Errorf("invalid compression %q: expected auto, none, or zstd", value)
	}
}
