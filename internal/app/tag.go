package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strconv"
	"strings"

	"koru/internal/document"
	"koru/internal/search"
	"koru/internal/store"
	"koru/internal/store/documents"
	"koru/internal/store/tags"
)

func runTag(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: koru tag add|remove|list ...")
	}

	switch args[0] {
	case "add":
		return runTagAdd(args[1:])
	case "remove":
		return runTagRemove(args[1:])
	case "list":
		return runTagList(args[1:])
	default:
		return fmt.Errorf("unknown tag command: %s", args[0])
	}
}

func runTagAdd(args []string) error {
	flags := flag.NewFlagSet("tag add", flag.ContinueOnError)
	dataDir := flags.String("data-dir", ".koru", "koru data directory")

	if err := flags.Parse(normalizeFlagArgs(flags, args)); err != nil {
		return err
	}
	if flags.NArg() != 2 {
		return errors.New("usage: koru tag add [flags] <document-id> <tag>")
	}

	documentID, err := parseDocumentID(flags.Arg(0))
	if err != nil {
		return err
	}

	ctx := context.Background()
	tagService, index, closeDB, err := openTagCommand(ctx, *dataDir)
	if err != nil {
		return err
	}
	defer closeDB()

	if err := tagService.AddDocumentTag(ctx, documentID, flags.Arg(1)); err != nil {
		return err
	}
	if err := updateIndexedTags(ctx, tagService, index, documentID); err != nil {
		return err
	}

	fmt.Printf("tagged document %d with %s\n", documentID, document.NormalizeTagName(flags.Arg(1)))
	return nil
}

func runTagRemove(args []string) error {
	flags := flag.NewFlagSet("tag remove", flag.ContinueOnError)
	dataDir := flags.String("data-dir", ".koru", "koru data directory")

	if err := flags.Parse(normalizeFlagArgs(flags, args)); err != nil {
		return err
	}
	if flags.NArg() != 2 {
		return errors.New("usage: koru tag remove [flags] <document-id> <tag>")
	}

	documentID, err := parseDocumentID(flags.Arg(0))
	if err != nil {
		return err
	}

	ctx := context.Background()
	tagService, index, closeDB, err := openTagCommand(ctx, *dataDir)
	if err != nil {
		return err
	}
	defer closeDB()

	if err := tagService.RemoveDocumentTag(ctx, documentID, flags.Arg(1)); err != nil {
		return err
	}
	if err := updateIndexedTags(ctx, tagService, index, documentID); err != nil {
		return err
	}

	fmt.Printf("removed tag %s from document %d\n", document.NormalizeTagName(flags.Arg(1)), documentID)
	return nil
}

func runTagList(args []string) error {
	flags := flag.NewFlagSet("tag list", flag.ContinueOnError)
	dataDir := flags.String("data-dir", ".koru", "koru data directory")

	if err := flags.Parse(normalizeFlagArgs(flags, args)); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return errors.New("usage: koru tag list [flags] <document-id>")
	}

	documentID, err := parseDocumentID(flags.Arg(0))
	if err != nil {
		return err
	}

	ctx := context.Background()
	tagService, _, closeDB, err := openTagCommand(ctx, *dataDir)
	if err != nil {
		return err
	}
	defer closeDB()

	tags, err := tagService.ListDocumentTags(ctx, documentID)
	if err != nil {
		return err
	}
	for _, tag := range tags {
		fmt.Println(tag.Name)
	}
	return nil
}

func openTagCommand(ctx context.Context, dataDir string) (*document.TagService, *search.SQLiteIndex, func(), error) {
	database, err := store.Open(ctx, store.Config{
		DataDir: dataDir,
		File:    "koru.db",
	})
	if err != nil {
		return nil, nil, nil, err
	}

	docRepo := documents.New(database)
	tagRepo := tags.New(database)
	closeDB := func() {
		_ = database.Close()
	}

	return document.NewTagService(tagRepo, docRepo), search.NewSQLiteIndex(database), closeDB, nil
}

func updateIndexedTags(ctx context.Context, tagService *document.TagService, index *search.SQLiteIndex, documentID int64) error {
	tags, err := tagService.ListDocumentTags(ctx, documentID)
	if err != nil {
		return err
	}

	names := make([]string, 0, len(tags))
	for _, tag := range tags {
		names = append(names, tag.Name)
	}

	return index.UpdateTags(ctx, documentID, strings.Join(names, " "))
}

func parseDocumentID(value string) (int64, error) {
	documentID, err := strconv.ParseInt(value, 10, 64)
	if err != nil || documentID <= 0 {
		return 0, fmt.Errorf("invalid document id: %s", value)
	}
	return documentID, nil
}
