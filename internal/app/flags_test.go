package app

import (
	"flag"
	"reflect"
	"testing"
)

func TestNormalizeFlagArgsMovesFlagsBeforePositionals(t *testing.T) {
	flags := flag.NewFlagSet("test", flag.ContinueOnError)
	flags.Bool("overwrite", false, "")
	flags.String("data-dir", ".koru", "")

	args := []string{"1", ".", "--overwrite", "-data-dir", "/tmp/koru"}
	got := normalizeFlagArgs(flags, args)
	want := []string{"--overwrite", "-data-dir", "/tmp/koru", "1", "."}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("normalizeFlagArgs() = %#v, want %#v", got, want)
	}
}

func TestNormalizeFlagArgsKeepsTerminatorPositionals(t *testing.T) {
	flags := flag.NewFlagSet("test", flag.ContinueOnError)
	flags.Bool("overwrite", false, "")

	args := []string{"1", "--", "--overwrite"}
	got := normalizeFlagArgs(flags, args)
	want := []string{"1", "--overwrite"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("normalizeFlagArgs() = %#v, want %#v", got, want)
	}
}
