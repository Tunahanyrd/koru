package app

import (
	"context"
	"flag"
	"fmt"
	"os"
	"text/tabwriter"

	"koru/internal/document"
	"koru/internal/store"
	"koru/internal/store/documents"
	"koru/internal/store/tags"
)

func runList(args []string) error {
	flags := flag.NewFlagSet("list", flag.ContinueOnError)
	dataDir := flags.String("data-dir", ".koru", "koru data directory")
	limit := flags.Int("limit", 50, "maximum documents to show")
	offset := flags.Int("offset", 0, "documents to skip")
	includeDeleted := flags.Bool("all", false, "include deleted documents")
	trashedOnly := flags.Bool("trash", false, "list only trashed documents")
	tagName := flags.String("tag", "", "list documents with this tag")

	if err := flags.Parse(normalizeFlagArgs(flags, args)); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("usage: koru list [flags]")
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
	filter := document.ListFilter{
		Limit:          *limit,
		Offset:         *offset,
		IncludeDeleted: *includeDeleted,
	}

	if *tagName != "" {
		tagRepo := tags.New(database)
		tagService := document.NewTagService(tagRepo, repo)
		tag, err := tagService.GetTagByName(ctx, *tagName)
		if err != nil {
			return err
		}
		filter.TagID = &tag.ID
	}

	if *trashedOnly {
		filter.OnlyDeleted = true
		entries, err := repo.ListWithTags(ctx, filter)
		if err != nil {
			return err
		}

		if len(entries) == 0 {
			fmt.Println("no documents")
			return nil
		}

		return printDocumentList(entries)
	}

	entries, err := repo.ListWithTags(ctx, filter)
	if err != nil {
		return err
	}

	if len(entries) == 0 {
		fmt.Println("no documents")
		return nil
	}

	return printDocumentList(entries)
}

func printDocumentList(entries []documents.DocumentListEntry) error {
	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "ID\tNAME\tSTATUS\tTAGS\tIMPORTED")

	for _, entry := range entries {
		doc := entry.Document
		tags := entry.Tags
		if tags == "" {
			tags = "-"
		}
		fmt.Fprintf(
			writer,
			"%d\t%s\t%s\t%s\t%s\n",
			doc.ID,
			doc.DisplayName,
			doc.Status,
			tags,
			doc.ImportedAt.Local().Format("2006-01-02 15:04"),
		)
	}

	return writer.Flush()
}
