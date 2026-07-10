package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"sync"
	"time"

	"koru/internal/frontend"
)

func runDesktop(args []string) error {
	flags := flag.NewFlagSet("desktop", flag.ContinueOnError)
	dataDir := flags.String("data-dir", ".koru", "koru data directory")
	detach := flags.Bool("detach", false, "start the desktop app in the background and return immediately")
	foreground := flags.Bool("foreground", false, "keep the desktop app attached to this terminal")

	if err := flags.Parse(normalizeFlagArgs(flags, args)); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return flag.ErrHelp
	}
	if *detach && *foreground {
		return fmt.Errorf("--detach and --foreground cannot be used together")
	}
	if !*foreground && os.Getenv("KORU_DESKTOP_CHILD") == "" {
		return startDetachedDesktop(*dataDir)
	}

	ctx, cancel := context.WithCancel(context.Background())

	cleanup := func() {}
	cleanup, err := startBackgroundWorkers(ctx, *dataDir, 2*time.Second)
	if err != nil {
		log.Printf("Background OCR worker disabled: %v", err)
	}

	var exitOnce sync.Once
	onClosed := func(err error) {
		exitOnce.Do(func() {
			cancel()
			cleanup()
			if err != nil {
				log.Printf("Koru desktop closed with error: %v", err)
				os.Exit(1)
			}
			os.Exit(0)
		})
	}

	return frontend.Run(ctx, frontend.Config{
		DataDir:        *dataDir,
		Version:        Version,
		OnWindowClosed: onClosed,
	})
}

func startDetachedDesktop(dataDir string) error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve executable: %w", err)
	}
	cmd := exec.Command(exe, "desktop", "-data-dir", dataDir)
	cmd.Env = append(os.Environ(), "KORU_DESKTOP_CHILD=1")
	configureDetachedCommand(cmd)
	devNull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		return fmt.Errorf("open devnull: %w", err)
	}
	defer devNull.Close()
	cmd.Stdin = devNull
	cmd.Stdout = devNull
	cmd.Stderr = devNull
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start detached desktop: %w", err)
	}
	pid := cmd.Process.Pid
	if err := cmd.Process.Release(); err != nil {
		return fmt.Errorf("release detached desktop process: %w", err)
	}
	fmt.Printf("koru desktop started in background (pid %d)\n", pid)
	return nil
}
