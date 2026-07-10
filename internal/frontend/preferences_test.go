package frontend

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestDesktopPreferencesRoundTripAndNormalize(t *testing.T) {
	dataDir := t.TempDir()
	prefs := desktopPreferences{
		Layout:       layoutCluster,
		ShowAllEdges: true,
		Zoom:         1.25,
		UIScale:      1.15,
	}
	if err := saveDesktopPreferences(dataDir, prefs); err != nil {
		t.Fatalf("save preferences: %v", err)
	}

	got := loadDesktopPreferences(dataDir)
	if got != prefs {
		t.Fatalf("preferences = %+v, want %+v", got, prefs)
	}

	prefs.UIScale = 1.8
	if err := saveDesktopPreferences(dataDir, prefs); err != nil {
		t.Fatalf("save large ui scale: %v", err)
	}
	got = loadDesktopPreferences(dataDir)
	if got.UIScale != 1.8 {
		t.Fatalf("ui scale = %.2f, want 1.8", got.UIScale)
	}

	if err := os.WriteFile(filepath.Join(dataDir, "desktop-settings.json"), []byte(`{"layout":"bad","zoom":9,"ui_scale":9,"language":"xx"}`), 0o644); err != nil {
		t.Fatalf("write bad preferences: %v", err)
	}
	got = loadDesktopPreferences(dataDir)
	if got.Layout != layoutFree || got.Zoom != 1 || got.UIScale != 1 {
		t.Fatalf("normalized preferences = %+v", got)
	}
}

func TestDesktopPreferencesIgnoreLegacyLanguage(t *testing.T) {
	dataDir := t.TempDir()
	path := filepath.Join(dataDir, "desktop-settings.json")
	legacy := []byte(`{"layout":"radial","zoom":1.2,"ui_scale":1.1,"language":"tr"}`)
	if err := os.WriteFile(path, legacy, 0o644); err != nil {
		t.Fatalf("write legacy preferences: %v", err)
	}

	prefs := loadDesktopPreferences(dataDir)
	if prefs.Layout != layoutRadial || prefs.Zoom != 1.2 || prefs.UIScale != 1.1 {
		t.Fatalf("legacy preferences = %+v", prefs)
	}
	if err := saveDesktopPreferences(dataDir, prefs); err != nil {
		t.Fatalf("save normalized preferences: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read normalized preferences: %v", err)
	}
	if bytes.Contains(raw, []byte(`"language"`)) {
		t.Fatalf("legacy language field was persisted: %s", raw)
	}
}
