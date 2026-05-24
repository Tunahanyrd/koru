package app

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"

	"koru/internal/blob"
	"koru/internal/doctor"
	"koru/internal/document"
	"koru/internal/search"
	"koru/internal/store"
	"koru/internal/store/documents"
	"koru/internal/store/jobs"
)

func runDoctor(args []string) error {
	flags := flag.NewFlagSet("doctor", flag.ContinueOnError)
	dataDir := flags.String("data-dir", ".koru", "koru data directory")
	full := flags.Bool("full", false, "run SHA-256 file hash checks")
	jsonOutput := flags.Bool("json", false, "print JSON report")
	repairDerived := flags.Bool("repair-derived", false, "queue OCR rebuilds for missing derived data")
	pruneOrphans := flags.Bool("prune-orphans", false, "delete orphan files that are old enough to prune safely")
	rebuildSearch := flags.Bool("rebuild-search", false, "rebuild the search index")
	maxConcurrency := flags.Int("max-concurrency", 0, "maximum concurrent file checks; 0 reads setting")

	if err := flags.Parse(normalizeFlagArgs(flags, args)); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("usage: koru doctor [--full] [--json] [--repair-derived] [--prune-orphans] [--rebuild-search] [--max-concurrency N]")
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

	concurrency := *maxConcurrency
	if concurrency <= 0 {
		concurrency, err = store.GetDoctorMaxConcurrency(ctx, database)
		if err != nil {
			return fmt.Errorf("read doctor max concurrency setting: %w", err)
		}
	}

	engine := doctor.NewDiagnosticEngine(database, *dataDir)
	report, err := engine.RunDiagnostics(ctx, doctor.DoctorOptions{
		QuickScan:      !*full,
		MaxConcurrency: concurrency,
	})
	if err != nil {
		return err
	}

	if *repairDerived || *pruneOrphans {
		for _, issue := range report.Issues {
			if shouldApplyDoctorFix(issue, *repairDerived, *pruneOrphans) {
				if err := engine.ApplyFix(ctx, issue); err != nil {
					return fmt.Errorf("apply fix for %s: %w", issue.Code, err)
				}
			}
		}
	}

	if *rebuildSearch {
		storage := blob.NewStorage(*dataDir)
		docRepo := documents.New(database)
		searchIndex := search.NewSQLiteIndex(database)
		jobsRepo := jobs.New(database)
		service := document.NewService(&storage, docRepo, nil, searchIndex, jobsRepo)
		if err := service.RebuildIndex(ctx, *dataDir); err != nil {
			return fmt.Errorf("rebuild search index: %w", err)
		}
	}

	if *jsonOutput {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(report)
	}

	printDoctorReport(report)
	return nil
}

func shouldApplyDoctorFix(issue doctor.Issue, repairDerived, pruneOrphans bool) bool {
	if !issue.Fixable {
		return false
	}

	switch issue.Code {
	case doctor.CodeMissingDerivedFile:
		return repairDerived
	case doctor.CodeOrphanBlobFile, doctor.CodeOrphanDerivedFile:
		return pruneOrphans
	default:
		return false
	}
}

func printDoctorReport(report doctor.HealthReport) {
	fmt.Printf("checked documents: %d\n", report.CheckedDocs)
	fmt.Printf("checked blobs: %d\n", report.CheckedBlobs)
	fmt.Printf("checked derived: %d\n", report.CheckedDerived)
	fmt.Printf("checked jobs: %d\n", report.CheckedJobs)

	if len(report.Issues) == 0 {
		fmt.Println("no issues found")
		return
	}

	fmt.Printf("issues: %d\n", len(report.Issues))
	for _, issue := range report.Issues {
		fmt.Printf("[%s] %s: %s\n", issue.Severity, issue.Code, issue.Description)
		if issue.FilePath != "" {
			fmt.Printf("  file: %s\n", issue.FilePath)
		}
		if issue.Fixable {
			fmt.Println("  fixable: true")
		}
	}
}
