package app

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"os"

	"koru/internal/store"
	"koru/internal/store/documents"
)

func runGraph(args []string) error {
	flags := flag.NewFlagSet("graph", flag.ContinueOnError)
	dataDir := flags.String("data-dir", ".koru", "koru data directory")
	jsonOutput := flags.Bool("json", false, "print JSON graph")

	if err := flags.Parse(normalizeFlagArgs(flags, args)); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("usage: koru graph [--json]")
	}
	if !*jsonOutput {
		return errors.New("usage: koru graph --json")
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

	graph, err := documents.New(database).Graph(ctx)
	if err != nil {
		return err
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(graph)
}
