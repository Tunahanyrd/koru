package app

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"koru/internal/blob"
	"koru/internal/job"
	"koru/internal/ocr"
	"koru/internal/search"
	"koru/internal/store"
	"koru/internal/store/documents"
	"koru/internal/store/jobs"
)

func runWork(args []string) error {
	flags := flag.NewFlagSet("work", flag.ContinueOnError)
	dataDir := flags.String("data-dir", ".koru", "koru data directory")
	interval := flags.Duration("interval", 5*time.Second, "polling interval for the worker")

	if err := flags.Parse(normalizeFlagArgs(flags, args)); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	database, err := store.Open(ctx, store.Config{
		DataDir: *dataDir,
		File:    "koru.db",
	})
	if err != nil {
		return err
	}
	defer database.Close()

	activeWorkers, err := store.GetActiveWorkers(ctx, database)
	if err != nil {
		return fmt.Errorf("read active workers setting: %w", err)
	}

	log.Printf("Initializing background worker (Concurrency: %d, Interval: %v)\n", activeWorkers, *interval)

	storage := blob.NewStorage(*dataDir)
	docRepo := documents.New(database)
	jobsRepo := jobs.New(database)
	searchIndex := search.NewSQLiteIndex(database)

	pdfRenderer, err := ocr.NewPDFiumRenderer(ocr.PDFiumConfig{})
	if err != nil {
		return fmt.Errorf("initialize PDF renderer: %w", err)
	}
	defer pdfRenderer.Close()

	ocrEngine := ocr.NewTesseractEngine("")
	ocrService := &ocr.Service{
		PDFService: &ocr.PDFService{
			Renderer: pdfRenderer,
			Engine:   ocrEngine,
		},
		ImageEngine: ocrEngine,
	}

	for i := 0; i < activeWorkers; i++ {
		worker := job.NewWorker(jobsRepo, docRepo, &storage, ocrService, searchIndex, *dataDir)
		go worker.Start(ctx, *interval)
	}

	<-ctx.Done()
	log.Println("Shutting down background workers...")
	return nil
}
