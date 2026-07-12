package main

import (
	"os"

	"koru/internal/app"
)

func main() {
	if err := app.Run(desktopArgs(os.Args[1:])); err != nil {
		reportStartupError(err)
		os.Exit(1)
	}
}

func desktopArgs(args []string) []string {
	command := make([]string, 0, len(args)+2)
	command = append(command, "desktop", "--foreground")
	return append(command, args...)
}
