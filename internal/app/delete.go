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

func runDelete(args []string) error {
	flags := flag.NewFlagSet("delete", flag.ContinueOnError)
	dataDir := flags.String("data-dir", ".koru", "koru data directory")

	if err := flags.Parse(normalizeFlagArgs(flags, args)); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return errors.New("usage: koru delete [flags] <document-id>")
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

	doc, err := repo.Get(ctx, documentID)
	if err != nil {
		return err
	}

	if err := repo.SoftDelete(ctx, documentID); err != nil {
		return err
	}

	fmt.Printf("deleted document %d: %s\n", doc.ID, doc.DisplayName)
	return nil
}
