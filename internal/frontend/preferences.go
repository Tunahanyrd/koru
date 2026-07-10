package frontend

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const (
	minUIScale = 0.8
	maxUIScale = 2.0
)

type desktopPreferences struct {
	Layout       layoutMode `json:"layout"`
	ShowAllEdges bool       `json:"show_all_edges"`
	Zoom         float32    `json:"zoom"`
	UIScale      float32    `json:"ui_scale"`
}

func defaultDesktopPreferences() desktopPreferences {
	return desktopPreferences{
		Layout:  layoutFree,
		Zoom:    1,
		UIScale: 1,
	}
}

func loadDesktopPreferences(dataDir string) desktopPreferences {
	path := desktopPreferencesPath(dataDir)
	raw, err := os.ReadFile(path)
	if err != nil {
		return defaultDesktopPreferences()
	}

	prefs := defaultDesktopPreferences()
	if err := json.Unmarshal(raw, &prefs); err != nil {
		return defaultDesktopPreferences()
	}
	return normalizeDesktopPreferences(prefs)
}

func saveDesktopPreferences(dataDir string, prefs desktopPreferences) error {
	prefs = normalizeDesktopPreferences(prefs)
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(prefs, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(desktopPreferencesPath(dataDir), append(raw, '\n'), 0o644)
}

func normalizeDesktopPreferences(prefs desktopPreferences) desktopPreferences {
	switch prefs.Layout {
	case layoutFree, layoutAuto, layoutInbox, layoutCluster, layoutRadial:
	default:
		prefs.Layout = layoutFree
	}
	if prefs.Zoom < 0.55 || prefs.Zoom > 1.9 {
		prefs.Zoom = 1
	}
	if prefs.UIScale < minUIScale || prefs.UIScale > maxUIScale {
		prefs.UIScale = 1
	}
	return prefs
}

func desktopPreferencesPath(dataDir string) string {
	return filepath.Join(dataDir, "desktop-settings.json")
}
