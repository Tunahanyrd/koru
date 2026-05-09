package app

import (
	"flag"
	"strings"
)

type boolFlag interface {
	IsBoolFlag() bool
}

func normalizeFlagArgs(flags *flag.FlagSet, args []string) []string {
	normalized := make([]string, 0, len(args))
	positionals := make([]string, 0, len(args))

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positionals = append(positionals, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			positionals = append(positionals, arg)
			continue
		}

		normalized = append(normalized, arg)
		name := flagName(arg)
		if name == "" || strings.Contains(name, "=") || isBoolFlag(flags, name) {
			continue
		}
		if i+1 < len(args) {
			i++
			normalized = append(normalized, args[i])
		}
	}

	return append(normalized, positionals...)
}

func flagName(arg string) string {
	name := strings.TrimLeft(arg, "-")
	if name == "" {
		return ""
	}
	if before, _, ok := strings.Cut(name, "="); ok {
		return before
	}
	return name
}

func isBoolFlag(flags *flag.FlagSet, name string) bool {
	f := flags.Lookup(name)
	if f == nil {
		return false
	}
	bf, ok := f.Value.(boolFlag)
	return ok && bf.IsBoolFlag()
}
