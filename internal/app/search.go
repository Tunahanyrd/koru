package app

import (
	"context"
	"flag"
	"fmt"
	"koru/internal/document"
	"koru/internal/search"
	"koru/internal/store"
	"koru/internal/store/documents"
	"os"
	"strings"
	"text/tabwriter"
)

func runSearch(args []string) error {
	flags := flag.NewFlagSet("search", flag.ContinueOnError)
	dataDir := flags.String("data-dir", ".koru", "koru data directory")
	limit := flags.Int("limit", 0, "maximum documents to show")

	if err := flags.Parse(normalizeFlagArgs(flags, args)); err != nil {
		return err
	}

	query := strings.Join(flags.Args(), " ")
	if strings.TrimSpace(query) == "" {
		return nil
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
	index := search.NewSQLiteIndex(database)
	results, err := index.Search(ctx, query, *limit)
	if err != nil {
		return err
	}
	if len(results) == 0 {
		return nil
	}

	documentIDs := make([]int64, 0, len(results))
	for _, result := range results {
		documentIDs = append(documentIDs, result.DocumentID)
	}

	docs, err := repo.BulkGet(ctx, documentIDs)
	if err != nil {
		return err
	}

	return printDocumentsFlat(docs)
}

func printDocumentsFlat(docs []document.Document) error {
	if len(docs) == 0 {
		return nil
	}

	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "ID\tNAME\tSTATUS\tMIME\tIMPORTED")

	for _, doc := range docs {
		fmt.Fprintf(
			writer,
			"%d\t%s\t%s\t%s\t%s\n",
			doc.ID,
			doc.DisplayName,
			doc.Status,
			doc.MimeType,
			doc.ImportedAt.Local().Format("2006-01-02 15:04"),
		)
	}

	return writer.Flush()
}
