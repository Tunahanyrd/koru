package app

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"koru/internal/db"
	"koru/internal/document"
)

func runList(args []string) error {
	flags := flag.NewFlagSet("list", flag.ContinueOnError)
	dataDir := flags.String("data-dir", ".koru", "koru data directory")
	limit := flags.Int("limit", 50, "maximum documents to show")
	offset := flags.Int("offset", 0, "documents to skip")
	includeDeleted := flags.Bool("all", false, "include deleted documents")
	trashedOnly := flags.Bool("trash", false, "list only trashed documents")
	flat := flags.Bool("flat", false, "show documents as a table instead of a folder tree")

	if err := flags.Parse(normalizeFlagArgs(flags, args)); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("usage: koru list [flags]")
	}

	ctx := context.Background()
	database, err := db.Open(ctx, db.Config{
		DataDir: *dataDir,
		File:    "koru.db",
	})
	if err != nil {
		return err
	}
	defer database.Close()

	repo := db.NewDocumentRepository(database)

	if *trashedOnly {
		docs, err := repo.ListTrash(ctx, document.ListFilter{
			Limit:  *limit,
			Offset: *offset,
		})
		if err != nil {
			return err
		}

		if len(docs) == 0 {
			fmt.Println("no documents")
			return nil
		}

		if *flat {
			return printFlatDocuments(docs)
		}

		printTrashList(docs)
		return nil
	}

	filter := document.ListFilter{
		Limit:          *limit,
		Offset:         *offset,
		IncludeDeleted: *includeDeleted,
	}

	entries, err := repo.ListWithFolderPaths(ctx, filter)
	if err != nil {
		return err
	}

	if len(entries) == 0 {
		fmt.Println("no documents")
		return nil
	}

	if *flat {
		return printFlatListEntries(entries)
	}

	printTreeList(entries)
	return nil
}

func printFlatListEntries(entries []db.DocumentListEntry) error {
	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "ID\tNAME\tSTATUS\tMIME\tIMPORTED")

	for _, entry := range entries {
		doc := entry.Document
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

func printTreeList(entries []db.DocumentListEntry) {
	printedFolders := map[string]bool{}

	for _, entry := range entries {
		printFolderPath(entry.FolderPath, printedFolders)

		depth := 0
		if entry.FolderPath != "" {
			depth = len(strings.Split(entry.FolderPath, "/"))
		}

		doc := entry.Document
		fmt.Printf(
			"%s%d  %s  %s  %s\n",
			strings.Repeat("  ", depth),
			doc.ID,
			doc.DisplayName,
			doc.Status,
			doc.ImportedAt.Local().Format("2006-01-02 15:04"),
		)
	}
}

func printFolderPath(path string, printed map[string]bool) {
	if path == "" {
		return
	}

	parts := strings.Split(path, "/")
	for i := range parts {
		current := strings.Join(parts[:i+1], "/")
		if printed[current] {
			continue
		}

		fmt.Printf("%s%s/\n", strings.Repeat("  ", i), parts[i])
		printed[current] = true
	}
}

func printFlatDocuments(docs []document.Document) error {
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

func printTrashList(docs []document.Document) {
	fmt.Println("Trash/")

	for _, doc := range docs {
		fmt.Printf(
			"  %d  %s  %s  %s\n",
			doc.ID,
			doc.DisplayName,
			doc.Status,
			doc.ImportedAt.Local().Format("2006-01-02 15:04"),
		)
	}
}
