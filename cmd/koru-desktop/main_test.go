package main

import (
	"reflect"
	"testing"
)

func TestDesktopArgs(t *testing.T) {
	got := desktopArgs([]string{"--data-dir", `C:\Users\test\Koru`})
	want := []string{"desktop", "--foreground", "--data-dir", `C:\Users\test\Koru`}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("desktopArgs() = %v, want %v", got, want)
	}
}
