package frontend

import (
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
		Language:     languageTurkish,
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
	if got.Layout != layoutFree || got.Zoom != 1 || got.UIScale != 1 || got.Language != languageEnglish {
		t.Fatalf("normalized preferences = %+v", got)
	}
}
