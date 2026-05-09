package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strconv"

	"docstore/internal/blob"
	"docstore/internal/db"
	"docstore/internal/document"
)

func runExport(args []string) error {
	flags := flag.NewFlagSet("export", flag.ContinueOnError)
	dataDir := flags.String("data-dir", ".docstore", "docstore data directory")

	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() < 1 || flags.NArg() > 2 {
		return errors.New("usage: docstore export [flags] <document-id> [out-dir]")
	}

	documentID, err := strconv.ParseInt(flags.Arg(0), 10, 64)
	if err != nil || documentID <= 0 {
		return fmt.Errorf("invalid document id: %s", flags.Arg(0))
	}

	outDir := "."
	if flags.NArg() == 2 {
		outDir = flags.Arg(1)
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
	service := document.NewService(&storage, repo, nil, nil)

	if err := service.Export(ctx, documentID, outDir); err != nil {
		return err
	}

	fmt.Printf("exported document %d\n", documentID)
	return nil
}
