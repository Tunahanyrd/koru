package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strconv"

	"koru/internal/blob"
	"koru/internal/document"
	"koru/internal/store"
	"koru/internal/store/documents"
	"koru/internal/store/jobs"
)

func runExport(args []string) error {
	flags := flag.NewFlagSet("export", flag.ContinueOnError)

	dataDir := flags.String(
		"data-dir",
		".koru",
		"koru data directory",
	)

	overwrite := flags.Bool(
		"overwrite",
		false,
		"overwrite existing files",
	)

	if err := flags.Parse(normalizeFlagArgs(flags, args)); err != nil {
		return err
	}
	if flags.NArg() < 1 || flags.NArg() > 2 {
		return errors.New("usage: koru export [flags] <document-id> [out-dir]")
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
	jobsRepo := jobs.New(database)
	service := document.NewService(&storage, repo, nil, nil, jobsRepo)

	if err := service.Export(ctx, documentID, outDir, *overwrite); err != nil {
		return err
	}

	fmt.Printf("exported document %d\n", documentID)
	return nil
}
