package frontend

import (
	"image/color"
	"math"
	"testing"
)

func TestPaletteTextContrast(t *testing.T) {
	tests := []struct {
		name       string
		foreground color.NRGBA
		background color.NRGBA
		minimum    float64
	}{
		{"body text on panel", palette.text, palette.panel, 7},
		{"body text on canvas", palette.text, palette.canvas, 7},
		{"muted text on panel", palette.muted, palette.panel, 4.5},
		{"muted text on canvas", palette.muted, palette.canvas, 4.5},
		{"sidebar text", palette.sidebarText, palette.sidebar, 7},
		{"sidebar secondary text", palette.sidebarMuted, palette.sidebar, 4.5},
		{"primary button text", palette.onAccent, palette.accent, 4.5},
		{"pressed danger button text", palette.onAccent, palette.danger, 4.5},
		{"danger text", palette.danger, palette.panel, 4.5},
		{"danger status", palette.danger, palette.dangerSoft, 4.5},
		{"warning status", palette.warn, palette.warnSoft, 4.5},
		{"info status", palette.info, palette.infoSoft, 4.5},
		{"success status", palette.success, palette.successSoft, 4.5},
		{"focus indicator", palette.focus, palette.canvas, 3},
		{"disabled text", palette.disabledText, palette.canvas, 3},
		{"control boundary on panel", palette.border, palette.panel, 3},
		{"control boundary on canvas", palette.border, palette.canvas, 3},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ratio := contrastRatio(test.foreground, test.background)
			if ratio < test.minimum {
				t.Fatalf("contrast ratio %.2f, want at least %.2f", ratio, test.minimum)
			}
		})
	}
}

func contrastRatio(a, b color.NRGBA) float64 {
	lighter := relativeLuminance(a)
	darker := relativeLuminance(b)
	if lighter < darker {
		lighter, darker = darker, lighter
	}
	return (lighter + 0.05) / (darker + 0.05)
}

func relativeLuminance(value color.NRGBA) float64 {
	linear := func(channel uint8) float64 {
		component := float64(channel) / 255
		if component <= 0.04045 {
			return component / 12.92
		}
		return math.Pow((component+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(value.R) + 0.7152*linear(value.G) + 0.0722*linear(value.B)
}
