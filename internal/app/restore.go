package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strconv"

	"koru/internal/store"
	"koru/internal/store/documents"
)

func runRestore(args []string) error {
	flags := flag.NewFlagSet("restore", flag.ContinueOnError)
	dataDir := flags.String("data-dir", ".koru", "koru data directory")

	if err := flags.Parse(normalizeFlagArgs(flags, args)); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return errors.New("usage: koru restore [flags] <document-id>")
	}

	documentID, err := strconv.ParseInt(flags.Arg(0), 10, 64)
	if err != nil || documentID <= 0 {
		return fmt.Errorf("invalid document id: %s", flags.Arg(0))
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

	repo := documents.New(database)

	if err := repo.Restore(ctx, documentID); err != nil {
		return err
	}

	doc, err := repo.Get(ctx, documentID)
	if err != nil {
		return err
	}

	fmt.Printf("restored document %d: %s\n", doc.ID, doc.DisplayName)
	return nil
}
