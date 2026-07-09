package frontend

import (
	"context"
	"fmt"
	"image"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

type settingsControls struct {
	layoutFree    widget.Clickable
	layoutAuto    widget.Clickable
	layoutInbox   widget.Clickable
	layoutCluster widget.Clickable
	layoutRadial  widget.Clickable
	edgesToggle   widget.Clickable
	uiScaleDec    widget.Clickable
	uiScaleReset  widget.Clickable
	uiScaleInc    widget.Clickable
	languageEN    widget.Clickable
	languageTR    widget.Clickable
	workersDec    widget.Clickable
	workersInc    widget.Clickable
	openDataDir   widget.Clickable
	moveDataDir   widget.Clickable
	openBackupDir widget.Clickable
	openTempDir   widget.Clickable
	runDoctor     widget.Clickable
	reload        widget.Clickable
}

type settingsLayoutMode int

const (
	settingsCompact settingsLayoutMode = iota
	settingsMedium
	settingsWide
)

func (m *model) handleSettingsInput(ctx context.Context, window *app.Window, gtx layout.Context) {
	if m.settings.layoutFree.Clicked(gtx) {
		m.setLayoutPreference(layoutFree)
	}
	if m.settings.layoutAuto.Clicked(gtx) {
		m.setLayoutPreference(layoutAuto)
	}
	if m.settings.layoutInbox.Clicked(gtx) {
		m.setLayoutPreference(layoutInbox)
	}
	if m.settings.layoutCluster.Clicked(gtx) {
		m.setLayoutPreference(layoutCluster)
	}
	if m.settings.layoutRadial.Clicked(gtx) {
		m.setLayoutPreference(layoutRadial)
	}
	if m.settings.edgesToggle.Clicked(gtx) {
		m.board.ShowAllEdges = !m.board.ShowAllEdges
		m.persistPreferences("display setting saved")
	}
	if m.settings.uiScaleDec.Clicked(gtx) {
		m.setUIScalePreference(m.uiScaleValue() - 0.05)
	}
	if m.settings.uiScaleReset.Clicked(gtx) {
		m.setUIScalePreference(1)
	}
	if m.settings.uiScaleInc.Clicked(gtx) {
		m.setUIScalePreference(m.uiScaleValue() + 0.05)
	}
	if m.settings.languageEN.Clicked(gtx) {
		m.setLanguagePreference(languageEnglish)
	}
	if m.settings.languageTR.Clicked(gtx) {
		m.setLanguagePreference(languageTurkish)
	}
	if m.settings.workersDec.Clicked(gtx) {
		m.updateActiveWorkers(ctx, window, m.snapshot.Settings.ActiveWorkers-1)
	}
	if m.settings.workersInc.Clicked(gtx) {
		m.updateActiveWorkers(ctx, window, m.snapshot.Settings.ActiveWorkers+1)
	}
	if m.settings.openDataDir.Clicked(gtx) {
		m.startControllerAction(ctx, window, "opening data directory", false, func(ctx context.Context) (string, error) {
			return m.controller.OpenDataDirectory(ctx)
		})
	}
	if m.settings.moveDataDir.Clicked(gtx) {
		m.startDataDirectoryMove(ctx, window)
	}
	if m.settings.openBackupDir.Clicked(gtx) {
		m.startControllerAction(ctx, window, "opening backup directory", false, func(ctx context.Context) (string, error) {
			return m.controller.OpenBackupDirectory(ctx)
		})
	}
	if m.settings.openTempDir.Clicked(gtx) {
		m.startControllerAction(ctx, window, "opening temporary directory", false, func(ctx context.Context) (string, error) {
			return m.controller.OpenTempDirectory(ctx)
		})
	}
	if m.settings.runDoctor.Clicked(gtx) {
		m.startDoctor(ctx, window)
	}
	if m.settings.reload.Clicked(gtx) {
		m.startReload(ctx, window)
	}
}

func (m *model) setLayoutPreference(mode layoutMode) {
	m.board.Layout = mode
	m.persistPreferences("layout " + string(mode) + " saved")
}

func (m *model) setZoomPreference(zoom float32) {
	if zoom < 0.55 {
		zoom = 0.55
	}
	if zoom > 1.9 {
		zoom = 1.9
	}
	m.board.Zoom = zoom
	m.persistPreferences(fmt.Sprintf("zoom %.0f%% saved", zoom*100))
}

func (m *model) setUIScalePreference(scale float32) {
	if scale < minUIScale {
		scale = minUIScale
	}
	if scale > maxUIScale {
		scale = maxUIScale
	}
	m.uiScale = scale
	m.persistPreferences(fmt.Sprintf("ui scale %.0f%% saved", scale*100))
}

func (m *model) setLanguagePreference(language uiLanguage) {
	m.language = language
	m.persistPreferences("language " + languageName(language) + " saved")
}

func (m *model) updateActiveWorkers(ctx context.Context, window *app.Window, count int) {
	if count < 1 {
		count = 1
	}
	if count > 32 {
		count = 32
	}
	m.startControllerAction(ctx, window, "updating worker setting", true, func(ctx context.Context) (string, error) {
		return m.controller.UpdateActiveWorkers(ctx, count)
	})
}

func (m *model) startDataDirectoryMove(ctx context.Context, window *app.Window) {
	m.openMoveDataDialog()
}

func (m *model) startDataDirectoryMoveTo(ctx context.Context, window *app.Window, targetDir string) {
	m.startAction(ctx, window, "moving data directory", func(ctx context.Context) actionResult {
		message, err := m.controller.MigrateDataDirectory(ctx, targetDir)
		if err != nil {
			return actionResult{Err: err}
		}
		newDataDir := m.controller.cfg.DataDir
		snapshot, err := LoadSnapshot(ctx, Config{DataDir: newDataDir})
		if err != nil {
			return actionResult{Err: err}
		}
		return actionResult{Message: message, Snapshot: &snapshot, DataDir: newDataDir}
	})
}

func (m *model) persistPreferences(message string) {
	if err := saveDesktopPreferences(dataDir(m.cfg), desktopPreferences{
		Layout:       m.board.Layout,
		ShowAllEdges: m.board.ShowAllEdges,
		Zoom:         m.board.Zoom,
		UIScale:      m.uiScaleValue(),
		Language:     m.language,
	}); err != nil {
		m.errText = "save settings: " + err.Error()
		return
	}
	m.errText = ""
	m.status = message
}

func (m *model) layoutSettings(gtx layout.Context) layout.Dimensions {
	fillRect(gtx, image.Rectangle{Max: gtx.Constraints.Max}, palette.canvas)
	return layout.Inset{Top: unit.Dp(22), Bottom: unit.Dp(22), Left: unit.Dp(26), Right: unit.Dp(26)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		mode, contentWidth := m.settingsLayoutFor(gtx.Constraints.Max.X)
		offsetX := (gtx.Constraints.Max.X - contentWidth) / 2
		if offsetX > 0 {
			defer op.Offset(image.Pt(offsetX, 0)).Push(gtx.Ops).Pop()
		}
		gtx.Constraints.Max.X = contentWidth
		gtx.Constraints.Min.X = contentWidth
		if mode == settingsWide {
			return m.layoutSettingsGrid(gtx)
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(m.layoutSettingsHeader),
			layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return m.settingsList.Layout(gtx, 4, func(gtx layout.Context, index int) layout.Dimensions {
					var dims layout.Dimensions
					switch index {
					case 0:
						dims = m.settingsSection(gtx, "Display", "UI scale, layout, and graph display.", m.settingsSectionHeight(mode, "display"), m.layoutDisplaySettings)
					case 1:
						dims = m.settingsSection(gtx, "Backend", "Workspace process settings.", m.settingsSectionHeight(mode, "backend"), m.layoutBackendSettings)
					case 2:
						dims = m.settingsSection(gtx, "Storage", "Local data and generated file locations.", m.settingsSectionHeight(mode, "storage"), m.layoutStorageSettings)
					default:
						dims = m.settingsSection(gtx, "Language", "Runtime language and regional display format.", m.settingsSectionHeight(mode, "language"), m.layoutLanguageSettings)
					}
					return layout.Inset{Bottom: unit.Dp(14)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return dims
					})
				})
			}),
		)
	})
}

func (m *model) settingsLayoutFor(maxWidth int) (settingsLayoutMode, int) {
	logical := m.logicalUIWidth(maxWidth)
	switch {
	case logical >= 980:
		width := m.ui(1120)
		if width > maxWidth {
			width = maxWidth
		}
		return settingsWide, width
	case logical >= 680:
		width := m.ui(760)
		if width > maxWidth {
			width = maxWidth
		}
		return settingsMedium, width
	default:
		return settingsCompact, maxWidth
	}
}

func (m *model) logicalUIWidth(px int) int {
	scale := m.uiScaleValue() * m.deviceDPScaleValue()
	if scale <= 0 {
		return px
	}
	return int(float32(px)/scale + 0.5)
}

func (m *model) settingsSectionHeight(mode settingsLayoutMode, section string) int {
	switch mode {
	case settingsCompact:
		switch section {
		case "display":
			return 430
		case "storage":
			return 430
		case "language":
			return 290
		default:
			return 280
		}
	case settingsMedium:
		switch section {
		case "display":
			return 300
		case "storage":
			return 320
		case "language":
			return 230
		default:
			return 220
		}
	default:
		switch section {
		case "backend":
			return 250
		case "language":
			return 260
		default:
			return 360
		}
	}
}

func (m *model) layoutSettingsGrid(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(m.layoutSettingsHeader),
		layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Start}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return m.settingsSection(gtx, "Display", "UI scale, layout, and graph display.", m.settingsSectionHeight(settingsWide, "display"), m.layoutDisplaySettings)
						}),
						layout.Rigid(layout.Spacer{Height: unit.Dp(14)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return m.settingsSection(gtx, "Storage", "Local data and generated file locations.", m.settingsSectionHeight(settingsWide, "storage"), m.layoutStorageSettings)
						}),
					)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(14)}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return m.settingsSection(gtx, "Backend", "Workspace process settings.", m.settingsSectionHeight(settingsWide, "backend"), m.layoutBackendSettings)
						}),
						layout.Rigid(layout.Spacer{Height: unit.Dp(14)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return m.settingsSection(gtx, "Language", "Runtime language and regional display format.", m.settingsSectionHeight(settingsWide, "language"), m.layoutLanguageSettings)
						}),
					)
				}),
			)
		}),
	)
}

func (m *model) layoutSettingsHeader(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return label(gtx, m.theme, "Settings", unit.Sp(24), palette.text)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(5)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return label(gtx, m.theme, "Desktop preferences for display, backend, storage, and language.", unit.Sp(13), palette.muted)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
	)
}

func (m *model) settingsSection(gtx layout.Context, title, caption string, height int, body layout.Widget) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, m.ui(height))
	if size.X < 1 {
		return layout.Dimensions{}
	}
	gtx.Constraints = layout.Exact(size)
	rect := image.Rectangle{Max: size}
	fillRRect(gtx, rect, 10, palette.panel)
	strokeRRect(gtx, rect, 10, 1, palette.border)
	layout.UniformInset(unit.Dp(18)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, m.theme, title, unit.Sp(18), palette.text)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(3)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, m.theme, caption, unit.Sp(12), palette.muted)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),
			layout.Rigid(body),
		)
	})
	return layout.Dimensions{Size: size}
}

func (m *model) layoutDisplaySettings(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.settingsRow(gtx, "Board layout", "Saved for new sessions", func(gtx layout.Context) layout.Dimensions {
				return m.settingsButtonGroup(gtx,
					settingButton{Click: &m.settings.layoutFree, Text: "Free", Width: 62, Active: m.board.Layout == layoutFree, Enabled: true},
					settingButton{Click: &m.settings.layoutAuto, Text: "Auto", Width: 64, Active: m.board.Layout == layoutAuto, Enabled: true},
					settingButton{Click: &m.settings.layoutInbox, Text: "Inbox", Width: 66, Active: m.board.Layout == layoutInbox, Enabled: true},
					settingButton{Click: &m.settings.layoutCluster, Text: "Cluster", Width: 78, Active: m.board.Layout == layoutCluster, Enabled: true},
					settingButton{Click: &m.settings.layoutRadial, Text: "Radial", Width: 72, Active: m.board.Layout == layoutRadial, Enabled: true},
				)
			})
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			currentScale := fmt.Sprintf("%.0f%%", m.uiScaleValue()*100)
			return m.settingsRow(gtx, "UI scale", "App chrome size", func(gtx layout.Context) layout.Dimensions {
				return m.settingsButtonGroup(gtx,
					settingButton{Click: &m.settings.uiScaleDec, Text: "-", Width: 42, Enabled: m.uiScaleValue() > minUIScale},
					settingButton{Click: nil, Text: currentScale, Width: 72, Active: true, Enabled: true},
					settingButton{Click: &m.settings.uiScaleInc, Text: "+", Width: 42, Enabled: m.uiScaleValue() < maxUIScale},
					settingButton{Click: &m.settings.uiScaleReset, Text: "Reset", Width: 66, Enabled: m.uiScaleValue() != 1},
				)
			})
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			value := "Selected-node edges"
			if m.board.ShowAllEdges {
				value = "All graph edges"
			}
			return m.settingsRow(gtx, "Graph edges", value, func(gtx layout.Context) layout.Dimensions {
				text := "Show all"
				if m.board.ShowAllEdges {
					text = "Selected only"
				}
				return m.settingsActionButton(gtx, &m.settings.edgesToggle, text, 118, m.board.ShowAllEdges, true)
			})
		}),
	)
}

func (m *model) layoutBackendSettings(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.settingsRow(gtx, "Import workers", fmt.Sprintf("%d active", m.snapshot.Settings.ActiveWorkers), func(gtx layout.Context) layout.Dimensions {
				return m.settingsStepper(gtx, &m.settings.workersDec, &m.settings.workersInc, m.snapshot.Settings.ActiveWorkers, 1, 32)
			})
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.settingsRow(gtx, "Workspace snapshot", fmt.Sprintf("Loaded %s", m.formatSettingTime(m.snapshot.LoadedAt)), func(gtx layout.Context) layout.Dimensions {
				return m.settingsActionButton(gtx, &m.settings.reload, "Reload", 78, false, true)
			})
		}),
	)
}

func (m *model) layoutStorageSettings(gtx layout.Context) layout.Dimensions {
	dataPath := absolutePath(m.snapshot.DataDir)
	backupPath := filepath.Join(dataPath, "backups")
	tempPath := filepath.Join(dataPath, "tmp")
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.settingsRow(gtx, "Data directory", truncateMiddle(dataPath, 56), func(gtx layout.Context) layout.Dimensions {
				return m.settingsButtonGroup(gtx,
					settingButton{Click: &m.settings.openDataDir, Text: "Open", Width: 74, Enabled: true},
					settingButton{Click: &m.settings.moveDataDir, Text: "Move...", Width: 86, Active: true, Enabled: true},
				)
			})
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			value := fmt.Sprintf("%d archives  %s", len(m.snapshot.Backups), truncateMiddle(backupPath, 38))
			return m.settingsRow(gtx, "Backups", value, func(gtx layout.Context) layout.Dimensions {
				return m.settingsActionButton(gtx, &m.settings.openBackupDir, "Open", 74, false, true)
			})
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.settingsRow(gtx, "Temp exports", truncateMiddle(tempPath, 56), func(gtx layout.Context) layout.Dimensions {
				return m.settingsActionButton(gtx, &m.settings.openTempDir, "Open", 74, false, true)
			})
		}),
	)
}

func (m *model) layoutLanguageSettings(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.settingsRow(gtx, "Interface language", languageName(m.language), func(gtx layout.Context) layout.Dimensions {
				return m.settingsButtonGroup(gtx,
					settingButton{Click: &m.settings.languageEN, Text: "English", Width: 82, Active: m.language == languageEnglish, Enabled: true},
					settingButton{Click: &m.settings.languageTR, Text: "Turkce", Width: 78, Active: m.language == languageTurkish, Enabled: true},
				)
			})
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			value := fmt.Sprintf("%s  %s", runtime.GOOS, m.formatSettingTime(m.snapshot.LoadedAt))
			return m.settingsRow(gtx, "Regional format", value, nil)
		}),
	)
}

func (m *model) settingsRow(gtx layout.Context, title, value string, controls layout.Widget) layout.Dimensions {
	if gtx.Constraints.Max.X < m.ui(640) {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, m.theme, title, unit.Sp(13), palette.text)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(3)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clippedLabel(gtx, m.theme, value, unit.Sp(12), palette.muted, 1)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if controls == nil {
					return layout.Dimensions{}
				}
				return controls(gtx)
			}),
		)
	}

	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = m.ui(190)
			gtx.Constraints.Max.X = m.ui(190)
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return label(gtx, m.theme, title, unit.Sp(13), palette.text)
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(3)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return clippedLabel(gtx, m.theme, value, unit.Sp(12), palette.muted, 1)
				}),
			)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			if controls == nil {
				return clippedLabel(gtx, m.theme, value, unit.Sp(12), palette.muted, 1)
			}
			return controls(gtx)
		}),
	)
}

type settingButton struct {
	Click   *widget.Clickable
	Text    string
	Width   int
	Active  bool
	Enabled bool
}

func (m *model) settingsButtonGroup(gtx layout.Context, buttons ...settingButton) layout.Dimensions {
	if m.settingsButtonGroupWidth(buttons...) > gtx.Constraints.Max.X && gtx.Constraints.Max.X > 0 {
		return m.settingsButtonGroupWrapped(gtx, buttons...)
	}
	return m.settingsButtonGroupRow(gtx, buttons...)
}

func (m *model) settingsButtonGroupWidth(buttons ...settingButton) int {
	total := 0
	for i, button := range buttons {
		if i > 0 {
			total += m.ui(7)
		}
		total += m.ui(button.Width)
	}
	return total
}

func (m *model) settingsButtonGroupRow(gtx layout.Context, buttons ...settingButton) layout.Dimensions {
	children := make([]layout.FlexChild, 0, len(buttons)*2)
	for i, button := range buttons {
		button := button
		if i > 0 {
			children = append(children, layout.Rigid(layout.Spacer{Width: unit.Dp(7)}.Layout))
		}
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.settingsActionButton(gtx, button.Click, button.Text, button.Width, button.Active, button.Enabled)
		}))
	}
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
}

func (m *model) settingsButtonGroupWrapped(gtx layout.Context, buttons ...settingButton) layout.Dimensions {
	rows := make([][]settingButton, 0, 2)
	row := make([]settingButton, 0, len(buttons))
	rowWidth := 0
	for _, button := range buttons {
		nextWidth := m.ui(button.Width)
		if len(row) > 0 {
			nextWidth += m.ui(7)
		}
		if len(row) > 0 && rowWidth+nextWidth > gtx.Constraints.Max.X {
			rows = append(rows, row)
			row = make([]settingButton, 0, len(buttons))
			rowWidth = 0
			nextWidth = m.ui(button.Width)
		}
		row = append(row, button)
		rowWidth += nextWidth
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}

	children := make([]layout.FlexChild, 0, len(rows)*2)
	for i, row := range rows {
		row := row
		if i > 0 {
			children = append(children, layout.Rigid(layout.Spacer{Height: unit.Dp(7)}.Layout))
		}
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.settingsButtonGroupRow(gtx, row...)
		}))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
}

func (m *model) settingsStepper(gtx layout.Context, minus, plus *widget.Clickable, value, min, max int) layout.Dimensions {
	return m.settingsButtonGroup(gtx,
		settingButton{Click: minus, Text: "-", Width: 42, Enabled: value > min},
		settingButton{Click: nil, Text: fmt.Sprintf("%d", value), Width: 58, Active: true, Enabled: true},
		settingButton{Click: plus, Text: "+", Width: 42, Enabled: value < max},
	)
}

func (m *model) settingsActionButton(gtx layout.Context, click *widget.Clickable, text string, width int, active bool, enabled bool) layout.Dimensions {
	layoutButton := func(gtx layout.Context) layout.Dimensions {
		size := image.Pt(m.ui(width), m.ui(34))
		gtx.Constraints = layout.Exact(size)
		rect := image.Rectangle{Max: size}
		bg := palette.panelAlt
		fg := palette.text
		border := palette.border
		if active {
			bg = palette.accent
			fg = palette.sidebarText
			border = palette.accent
		}
		if !enabled {
			bg = palette.canvas
			fg = palette.muted
			border = palette.border
		} else if click != nil && click.Pressed() {
			if active {
				bg = palette.borderStrong
			} else {
				bg = palette.accentSoft
			}
			border = palette.borderStrong
		} else if click != nil && click.Hovered() {
			if active {
				bg = palette.borderStrong
			} else {
				bg = palette.cardSelected
			}
		}
		fillRRect(gtx, rect, 8, bg)
		strokeRRect(gtx, rect, 8, 1, border)
		centerLabelAt(gtx, m.theme, rect, text, unit.Sp(13), fg)
		return layout.Dimensions{Size: size}
	}
	if click == nil || !enabled {
		return layoutButton(gtx)
	}
	return click.Layout(gtx, layoutButton)
}

func languageName(language uiLanguage) string {
	switch language {
	case languageTurkish:
		return "Turkce"
	default:
		return "English"
	}
}

func (m *model) formatSettingTime(value time.Time) string {
	if m.language == languageTurkish {
		return value.Local().Format("02.01.2006 15:04")
	}
	return value.Local().Format("2006-01-02 15:04")
}

func absolutePath(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return abs
}

func truncateMiddle(value string, max int) string {
	value = strings.TrimSpace(value)
	if len(value) <= max {
		return value
	}
	if max < 8 {
		return truncate(value, max)
	}
	head := (max - 3) / 2
	tail := max - 3 - head
	return value[:head] + "..." + value[len(value)-tail:]
}
