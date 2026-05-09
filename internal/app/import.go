package app

import (
	"context"
	"errors"
	"flag"
	"fmt"

	"docstore/internal/blob"
	"docstore/internal/db"
	"docstore/internal/document"
	"docstore/internal/search"
)

func runImport(args []string) error {
	flags := flag.NewFlagSet("import", flag.ContinueOnError)
	dataDir := flags.String("data-dir", ".docstore", "docstore data directory")
	compression := flags.String("compression", "zstd", "compression: none or zstd")
	level := flags.Int("compression-level", 3, "compression level")

	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return errors.New("usage: docstore import [flags] <path>")
	}

	ctx := context.Background()
	database, err := db.Open(ctx, db.Config{
		DataDir: *dataDir,
		File:    "docstore.db",
	})
	if err != nil {
		return err
	}
	defer database.Close()

	storage := blob.NewStorage(*dataDir)
	repo := db.NewDocumentRepository(database)
	searchIndex := search.NewSQLiteIndex(database)
	service := document.NewService(&storage, repo, nil, searchIndex)

	result, err := service.Import(ctx, document.ImportRequest{
		Path:             flags.Arg(0),
		Compression:      blob.Compression(*compression),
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
