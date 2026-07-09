package app

import (
	"context"
	"errors"
	"flag"
	"log"
	"time"

	"koru/internal/frontend"
)

func runDesktop(args []string) error {
	flags := flag.NewFlagSet("desktop", flag.ContinueOnError)
	dataDir := flags.String("data-dir", ".koru", "koru data directory")

	if err := flags.Parse(normalizeFlagArgs(flags, args)); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return flag.ErrHelp
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cleanup, err := startBackgroundWorkers(ctx, *dataDir, 2*time.Second)
	if err != nil {
		log.Printf("Background OCR worker disabled: %v", err)
	} else {
		defer cleanup()
	}

	return frontend.Run(ctx, frontend.Config{
		DataDir: *dataDir,
	})
}
