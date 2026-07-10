package frontend

import (
	"testing"
	"time"
)

func TestSettingsLayoutForUsesLogicalScaledWidth(t *testing.T) {
	m := &model{uiScale: 1.5, deviceDPScale: 1}

	mode, width := m.settingsLayoutFor(1500)
	if mode != settingsWide {
		t.Fatalf("mode = %v, want wide", mode)
	}
	if width != 1500 {
		t.Fatalf("wide width = %d, want constrained 1500", width)
	}

	mode, width = m.settingsLayoutFor(1200)
	if mode != settingsMedium {
		t.Fatalf("mode = %v, want medium", mode)
	}
	if width != 1140 {
		t.Fatalf("medium width = %d, want 1140", width)
	}

	mode, width = m.settingsLayoutFor(900)
	if mode != settingsCompact {
		t.Fatalf("mode = %v, want compact", mode)
	}
	if width != 900 {
		t.Fatalf("compact width = %d, want 900", width)
	}
}

func TestSettingsSectionHeightsSeparateMediumFromWide(t *testing.T) {
	m := &model{}
	if got := m.settingsSectionHeight(settingsMedium, "display"); got != 300 {
		t.Fatalf("medium display height = %d, want 300", got)
	}
	if got := m.settingsSectionHeight(settingsWide, "display"); got != 360 {
		t.Fatalf("wide display height = %d, want 360", got)
	}
	if got := m.settingsSectionHeight(settingsCompact, "storage"); got != 430 {
		t.Fatalf("compact storage height = %d, want 430", got)
	}
}

func TestSettingsBackendReloadRowUsesHorizontalLayoutWhenWide(t *testing.T) {
	m := &model{uiScale: 1, deviceDPScale: 1}
	if m.settingsRowIsCompact(500) {
		t.Fatal("500px settings card should keep Reload on the workspace snapshot row")
	}
	if !m.settingsRowIsCompact(400) {
		t.Fatal("400px settings card should preserve compact stacked controls")
	}

	m.uiScale = 1.25
	if m.settingsRowIsCompact(625) {
		t.Fatal("625 physical pixels at 125% should remain a 500px logical horizontal row")
	}
	if !m.settingsRowIsCompact(500) {
		t.Fatal("500 physical pixels at 125% should use the compact stacked row")
	}
}

func TestV1ApplicationSettingsAreEnglishOnly(t *testing.T) {
	if v1InterfaceLanguage != "English (v1)" {
		t.Fatalf("interface language = %q", v1InterfaceLanguage)
	}
	if settingsHeaderDescription != "Desktop preferences for display, processing, storage, and runtime details." {
		t.Fatalf("settings header = %q", settingsHeaderDescription)
	}
	m := &model{}
	if got := m.formatSettingTime(time.Date(2026, time.July, 10, 9, 8, 0, 0, time.Local)); got != "2026-07-10 09:08" {
		t.Fatalf("English-only timestamp = %q", got)
	}
}

func TestInspectorWidthScalesWithWindow(t *testing.T) {
	m := &model{uiScale: 1, deviceDPScale: 1}
	if got := m.inspectorWidth(900); got != 318 {
		t.Fatalf("small inspector width = %d, want 318", got)
	}
	if got := m.inspectorWidth(1600); got != 416 {
		t.Fatalf("medium inspector width = %d, want 416", got)
	}
	if got := m.inspectorWidth(2600); got != 520 {
		t.Fatalf("large inspector width = %d, want capped 520", got)
	}
}
