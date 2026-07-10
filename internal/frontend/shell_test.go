package frontend

import (
	"image"
	"testing"
	"time"

	"gioui.org/io/input"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

func TestShellLayoutKeepsPrimaryWorkspaceUsable(t *testing.T) {
	m := &model{uiScale: 1, deviceDPScale: 1, activeNav: navBoard}

	compact := m.shellLayoutFor(900)
	if compact.SidebarWidth != 184 {
		t.Fatalf("compact sidebar width = %d, want 184", compact.SidebarWidth)
	}
	if compact.ShowInspector {
		t.Fatal("compact shell unexpectedly shows inspector")
	}

	wide := m.shellLayoutFor(1360)
	if wide.SidebarWidth != 216 {
		t.Fatalf("wide sidebar width = %d, want 216", wide.SidebarWidth)
	}
	if !wide.ShowInspector {
		t.Fatal("wide board shell should show inspector")
	}

	m.activeNav = navStatus
	if m.shellLayoutFor(1360).ShowInspector {
		t.Fatal("status view should not reserve inspector space")
	}
}

func TestShellLayoutUsesLogicalWidthAtScaledUI(t *testing.T) {
	m := &model{uiScale: 1.25, deviceDPScale: 1, activeNav: navBoard}
	layout := m.shellLayoutFor(1500)
	if layout.ShowInspector {
		t.Fatal("1500 physical pixels at 125% is only 1200 logical pixels")
	}
	if layout.SidebarWidth != 270 {
		t.Fatalf("scaled sidebar width = %d, want 270", layout.SidebarWidth)
	}
}

func TestCenteredRectCapsPanelInsideMargin(t *testing.T) {
	root := image.Rect(10, 20, 410, 260)
	got := centeredRect(root, image.Pt(560, 304), 24)
	want := image.Rect(34, 44, 386, 236)
	if got != want {
		t.Fatalf("centeredRect = %v, want %v", got, want)
	}
}

func TestNavigationSectionsCoverEveryDestinationOnce(t *testing.T) {
	seen := make(map[navItem]int, len(navItems))
	for _, section := range navSections {
		if section.Label == "" {
			t.Fatal("navigation section has no label")
		}
		for _, item := range section.Items {
			seen[item]++
		}
	}
	for _, item := range navItems {
		if seen[item] != 1 {
			t.Fatalf("navigation item %q appears %d times, want once", item, seen[item])
		}
	}
}

func TestV1DesktopVersionSurface(t *testing.T) {
	if got := desktopVersionFor(Config{}); got != "devel" {
		t.Fatalf("desktopVersionFor(default) = %q, want devel", got)
	}
	if got := desktopVersionFor(Config{Version: "v1.2.3"}); got != "1.2.3" {
		t.Fatalf("desktopVersionFor(configured) = %q, want 1.2.3", got)
	}
	if got := statusDisplayText("workspace ready"); got != "Workspace ready" {
		t.Fatalf("statusDisplayText = %q", got)
	}
	if got := chromeActionDescription(system.ActionClose); got != "Close window" {
		t.Fatalf("close action description = %q", got)
	}
}

func TestEmptyDesktopShellRendersAtSupportedWindowSizes(t *testing.T) {
	for _, size := range []image.Point{
		image.Pt(900, 620),
		image.Pt(1100, 720),
		image.Pt(1360, 860),
	} {
		t.Run(size.String(), func(t *testing.T) {
			m := visualTestModel()
			var router input.Router
			gtx := layout.Context{
				Constraints: layout.Exact(size),
				Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
				Now:         time.Unix(1, 0),
				Ops:         new(op.Ops),
				Source:      router.Source(),
			}
			dims := m.layoutAppBody(gtx)
			if dims.Size != size {
				t.Fatalf("shell dimensions = %v, want %v", dims.Size, size)
			}
			router.Frame(gtx.Ops)
		})
	}
}

func TestEmptyDesktopShellRendersAtMaximumUIScale(t *testing.T) {
	size := image.Pt(900, 620)
	m := visualTestModel()
	m.uiScale = maxUIScale
	var router input.Router
	gtx := layout.Context{
		Constraints: layout.Exact(size),
		Metric:      unit.Metric{PxPerDp: maxUIScale, PxPerSp: maxUIScale},
		Now:         time.Unix(1, 0),
		Ops:         new(op.Ops),
		Source:      router.Source(),
	}
	if dims := m.layoutAppBody(gtx); dims.Size != size {
		t.Fatalf("maximum-scale shell dimensions = %v, want %v", dims.Size, size)
	}
	router.Frame(gtx.Ops)
}

func visualTestModel() *model {
	nav := make(map[navItem]*widget.Clickable, len(navItems))
	for _, item := range navItems {
		nav[item] = new(widget.Clickable)
	}
	return &model{
		theme:     material.NewTheme(),
		activeNav: navBoard,
		status:    "Workspace ready",
		version:   defaultDesktopVersion,
		nav:       nav,
		uiScale:   1,
		board: boardState{
			Zoom:   1,
			Layout: layoutFree,
		},
	}
}
