package frontend

import (
	"fmt"
	"image"
	"strings"

	"koru/internal/doctor"

	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"
)

func (m *model) layoutStatusHub(gtx layout.Context) layout.Dimensions {
	fillRect(gtx, image.Rectangle{Max: gtx.Constraints.Max}, palette.canvas)
	return layout.Inset{Top: unit.Dp(24), Bottom: unit.Dp(24), Left: unit.Dp(26), Right: unit.Dp(26)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		contentWidth := gtx.Constraints.Max.X
		if contentWidth > m.ui(1120) {
			contentWidth = m.ui(1120)
		}
		gtx.Constraints.Max.X = contentWidth
		gtx.Constraints.Min.X = contentWidth
		return m.statusList.Layout(gtx, 4, func(gtx layout.Context, index int) layout.Dimensions {
			var dims layout.Dimensions
			switch index {
			case 0:
				dims = m.statusHeader(gtx)
			case 1:
				dims = m.statusHealthPanel(gtx)
			case 2:
				dims = m.statusJobsPanel(gtx)
			default:
				dims = m.statusTagsPanel(gtx)
			}
			return layout.Inset{Bottom: unit.Dp(14)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return dims
			})
		})
	})
}

func (m *model) statusHeader(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return label(gtx, m.theme, "Status", unit.Sp(24), palette.text)
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(5)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return label(gtx, m.theme, "Health, jobs, and tag filters in one operational view.", unit.Sp(13), palette.muted)
				}),
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.settingsButtonGroup(gtx,
				settingButton{Click: &m.settings.runDoctor, Text: "Scan now", Width: 96, Enabled: true},
				settingButton{Click: &m.settings.reload, Text: "Reload", Width: 78, Enabled: true},
			)
		}),
	)
}

func (m *model) statusHealthPanel(gtx layout.Context) layout.Dimensions {
	rows := []inspectorRow{
		{"Scan mode", "Quick (hash checks skipped)"},
		{"Desktop action", "Report only; limited repairs use explicit CLI flags"},
		{"Documents", fmt.Sprintf("%d checked", m.snapshot.Health.CheckedDocs)},
		{"Blobs", fmt.Sprintf("%d checked", m.snapshot.Health.CheckedBlobs)},
		{"Derived", fmt.Sprintf("%d checked", m.snapshot.Health.CheckedDerived)},
		{"Jobs", fmt.Sprintf("%d checked", m.snapshot.Health.CheckedJobs)},
		{"Findings", fmt.Sprintf("%d", len(m.snapshot.Health.Issues))},
	}
	if len(m.snapshot.Health.Issues) > 0 {
		issue := m.snapshot.Health.Issues[0]
		rows = append(rows,
			inspectorRow{"First finding", truncate(string(issue.Severity)+" "+issue.Description, 92)},
			inspectorRow{"Repair guidance", doctorReportNextStep(m.snapshot.Health.Issues)},
		)
	}
	return m.statusPanel(gtx, "Storage health", "Quick scan; desktop reports findings and never changes stored data.", 350, rows)
}

func doctorFindingNextStep(issue doctor.Issue) string {
	if !issue.Fixable {
		return ""
	}
	switch issue.Code {
	case doctor.CodeMissingDerivedFile:
		return "Run: koru doctor --repair-derived"
	case doctor.CodeOrphanBlobFile, doctor.CodeOrphanDerivedFile:
		return "Run: koru doctor --prune-orphans"
	}
	return ""
}

func doctorReportNextStep(issues []doctor.Issue) string {
	for _, issue := range issues {
		if nextStep := doctorFindingNextStep(issue); nextStep != "" {
			return nextStep
		}
	}
	return "No supported auto-repair; review findings manually"
}

func (m *model) statusJobsPanel(gtx layout.Context) layout.Dimensions {
	return m.simplePanel(gtx, "Jobs", "Recent indexing, OCR, and maintenance jobs.", 300, func(gtx layout.Context) layout.Dimensions {
		if len(m.snapshot.Jobs) == 0 {
			return label(gtx, m.theme, "No background jobs", unit.Sp(13), palette.muted)
		}
		listSize := gtx.Constraints.Max
		if listSize.Y < m.ui(42) {
			listSize.Y = m.ui(42)
		}
		gtx.Constraints = layout.Exact(listSize)
		rowStep := m.ui(39)
		dims := m.statusJobsList.Layout(gtx, len(m.snapshot.Jobs), func(gtx layout.Context, index int) layout.Dimensions {
			job := m.snapshot.Jobs[index]
			return layout.Inset{Bottom: unit.Dp(7)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return m.statusRow(gtx,
					fmt.Sprintf("#%d", job.ID),
					fmt.Sprintf("doc:%d  %s  %s  attempts:%d", job.DocumentID, job.Kind, job.Status, job.Attempts),
				)
			})
		})
		if m.statusJobsList.Position.Length > listSize.Y {
			track := image.Rect(listSize.X-m.ui(6), m.ui(3), listSize.X-m.ui(2), listSize.Y-m.ui(3))
			m.drawScrollIndicator(gtx, track, m.statusJobsList.Position, rowStep)
		}
		return dims
	})
}

func (m *model) statusTagsPanel(gtx layout.Context) layout.Dimensions {
	height := 132 + len(m.snapshot.Tags)*40
	if height < 210 {
		height = 210
	}
	if height > 370 {
		height = 370
	}
	return m.simplePanel(gtx, "Tags", "Click a tag to filter the board and document list.", height, func(gtx layout.Context) layout.Dimensions {
		if len(m.snapshot.Tags) == 0 {
			return label(gtx, m.theme, "No tags in this workspace.", unit.Sp(13), palette.muted)
		}
		listSize := gtx.Constraints.Max
		if listSize.Y < m.ui(42) {
			listSize.Y = m.ui(42)
		}
		gtx.Constraints = layout.Exact(listSize)
		rowStep := m.ui(41)
		dims := m.statusTagsList.Layout(gtx, len(m.snapshot.Tags), func(gtx layout.Context, index int) layout.Dimensions {
			tag := m.snapshot.Tags[index]
			click := m.tagClicks[tag.Name]
			return layout.Inset{Bottom: unit.Dp(7)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					semantic.Button.Add(gtx.Ops)
					semantic.SelectedOp(m.filterTag == tag.Name).Add(gtx.Ops)
					bg := palette.panelAlt
					border := palette.border
					if m.filterTag == tag.Name {
						bg = palette.cardSelected
						border = palette.borderStrong
					} else if click.Hovered() {
						bg = palette.chip
					}
					rect := image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, m.ui(34))}
					fillRRect(gtx, rect, 8, bg)
					border, borderWidth := interactiveBorder(gtx, click, border)
					strokeRRect(gtx, insetRect(rect, borderWidth-1), 8, borderWidth, border)
					leftCenterLabelAt(gtx, m.theme, rect, m.ui(12), fmt.Sprintf("%s  %d documents", tag.Name, m.tagDocumentCount(tag.Name)), unit.Sp(13), palette.text)
					return layout.Dimensions{Size: rect.Max}
				})
			})
		})
		if m.statusTagsList.Position.Length > listSize.Y {
			track := image.Rect(listSize.X-m.ui(6), m.ui(3), listSize.X-m.ui(2), listSize.Y-m.ui(3))
			m.drawScrollIndicator(gtx, track, m.statusTagsList.Position, rowStep)
		}
		return dims
	})
}

func (m *model) tagDocumentCount(name string) int {
	count := 0
	for _, card := range m.snapshot.Documents {
		if cardHasTag(card, name) {
			count++
		}
	}
	return count
}

func (m *model) statusPanel(gtx layout.Context, title, caption string, height int, rows []inspectorRow) layout.Dimensions {
	return m.simplePanel(gtx, title, caption, height, func(gtx layout.Context) layout.Dimensions {
		children := make([]layout.FlexChild, 0, len(rows))
		for _, row := range rows {
			row := row
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = m.ui(112)
						gtx.Constraints.Max.X = m.ui(112)
						return clippedLabel(gtx, m.theme, row.Label, unit.Sp(12), palette.muted, 1)
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return clippedLabel(gtx, m.theme, row.Value, unit.Sp(13), palette.text, 1)
					}),
				)
			}))
			children = append(children, layout.Rigid(layout.Spacer{Height: unit.Dp(9)}.Layout))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

func (m *model) statusRow(gtx layout.Context, labelText, valueText string) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, m.ui(32))
	gtx.Constraints = layout.Exact(size)
	rect := image.Rectangle{Max: size}
	fillRRect(gtx, rect, 8, palette.panelAlt)
	strokeRRect(gtx, rect, 8, 1, palette.border)
	return layout.Inset{Top: unit.Dp(7), Left: unit.Dp(10), Right: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = m.ui(72)
				gtx.Constraints.Max.X = m.ui(72)
				return clippedLabel(gtx, m.theme, labelText, unit.Sp(12), palette.muted, 1)
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return clippedLabel(gtx, m.theme, valueText, unit.Sp(13), palette.text, 1)
			}),
		)
	})
}

func (m *model) layoutBackupRestore(gtx layout.Context) layout.Dimensions {
	fillRect(gtx, image.Rectangle{Max: gtx.Constraints.Max}, palette.canvas)
	return layout.Inset{Top: unit.Dp(24), Bottom: unit.Dp(24), Left: unit.Dp(26), Right: unit.Dp(26)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		contentWidth := gtx.Constraints.Max.X
		if contentWidth > m.ui(1120) {
			contentWidth = m.ui(1120)
		}
		gtx.Constraints.Max.X = contentWidth
		gtx.Constraints.Min.X = contentWidth
		return m.backupList.Layout(gtx, len(m.snapshot.Backups)+2, func(gtx layout.Context, index int) layout.Dimensions {
			if index == 0 {
				return layout.Inset{Bottom: unit.Dp(16)}.Layout(gtx, m.backupHeader)
			}
			if index == 1 && len(m.snapshot.Backups) == 0 {
				return m.emptyBackupPanel(gtx)
			}
			if index == 1 {
				return layout.Inset{Bottom: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return label(gtx, m.theme, "Archives", unit.Sp(16), palette.text)
				})
			}
			if len(m.snapshot.Backups) == 0 {
				return layout.Dimensions{}
			}
			backup := m.snapshot.Backups[index-2]
			return layout.Inset{Bottom: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return m.backupRow(gtx, backup)
			})
		})
	})
}

func (m *model) backupHeader(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return label(gtx, m.theme, "Backup / Restore", unit.Sp(24), palette.text)
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(5)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return label(gtx, m.theme, "Create archives and restore them into a separate data folder.", unit.Sp(13), palette.muted)
				}),
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.settingsButtonGroup(gtx,
				settingButton{Click: &m.backupBtn, Text: "Create", Width: 82, Active: true, Enabled: true},
				settingButton{Click: &m.restoreBtn, Text: "Restore", Width: 88, Enabled: true},
				settingButton{Click: &m.openBackups, Text: "Open folder", Width: 108, Enabled: true},
			)
		}),
	)
}

func (m *model) emptyBackupPanel(gtx layout.Context) layout.Dimensions {
	return m.simplePanel(gtx, "No backups yet", "Use Create to archive this workspace.", 150, func(gtx layout.Context) layout.Dimensions {
		return label(gtx, m.theme, "Backup archives will appear here after creation.", unit.Sp(13), palette.muted)
	})
}

func (m *model) backupRow(gtx layout.Context, backup BackupEntry) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, m.ui(74))
	gtx.Constraints = layout.Exact(size)
	rect := image.Rectangle{Max: size}
	if m.backupDel == nil {
		m.backupDel = make(map[string]*widget.Clickable)
	}
	click := m.backupDel[backup.Path]
	if click == nil {
		click = new(widget.Clickable)
		m.backupDel[backup.Path] = click
	}
	fillRRect(gtx, rect, 9, palette.panel)
	strokeRRect(gtx, rect, 9, 1, palette.border)
	layout.Inset{Top: unit.Dp(12), Bottom: unit.Dp(10), Left: unit.Dp(14), Right: unit.Dp(14)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return clippedLabel(gtx, m.theme, backup.Name, unit.Sp(15), palette.text, 1)
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(5)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						meta := fmt.Sprintf("%s  %s", backup.ModTime.Local().Format("2006-01-02 15:04"), humanSize(backup.Size))
						return clippedLabel(gtx, m.theme, meta, unit.Sp(12), palette.muted, 1)
					}),
				)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clippedLabel(gtx, m.theme, truncateMiddle(backup.Path, 58), unit.Sp(12), palette.muted, 1)
			}),
			layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.dangerButton(gtx, click, "Delete", 72, true)
			}),
		)
	})
	return layout.Dimensions{Size: size}
}

func (m *model) simplePanel(gtx layout.Context, title, caption string, height int, body layout.Widget) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, m.ui(height))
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
			layout.Flexed(1, body),
		)
	})
	return layout.Dimensions{Size: size}
}

func humanSize(size int64) string {
	units := []string{"bytes", "KB", "MB", "GB"}
	value := float64(size)
	unit := units[0]
	for i := 1; i < len(units) && value >= 1024; i++ {
		value /= 1024
		unit = units[i]
	}
	if unit == "bytes" {
		return fmt.Sprintf("%d B", size)
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.1f", value), "0"), ".") + " " + unit
}
