package frontend

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"koru/internal/backup"
	"koru/internal/document"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/io/system"
	"gioui.org/io/transfer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	gioexplorer "gioui.org/x/explorer"
)

func Run(ctx context.Context, cfg Config) error {
	errCh := make(chan error, 1)
	go func() {
		window := new(app.Window)
		cfg.ClientChrome = shouldUseClientChrome()
		options := []app.Option{
			app.Title("Koru — Local Document Workspace"),
			app.Size(unit.Dp(1360), unit.Dp(860)),
			app.MinSize(unit.Dp(900), unit.Dp(620)),
		}
		if cfg.ClientChrome {
			options = append(options, app.Decorated(false))
		}
		window.Option(options...)
		err := runWindow(ctx, window, cfg)
		if cfg.OnWindowClosed != nil {
			cfg.OnWindowClosed(err)
		}
		errCh <- err
	}()
	app.Main()
	return <-errCh
}

func shouldUseClientChrome() bool {
	if strings.TrimSpace(os.Getenv("KORU_SERVER_DECORATIONS")) != "" {
		return false
	}
	return strings.TrimSpace(os.Getenv("WAYLAND_DISPLAY")) != ""
}

func runWindow(ctx context.Context, window *app.Window, cfg Config) error {
	fileExplorer := gioexplorer.NewExplorer(window)
	cfg.Explorer = fileExplorer

	m, err := newModel(ctx, cfg)
	if err != nil {
		return err
	}

	windowCtx, cancelWindow := context.WithCancel(ctx)
	defer cancelWindow()

	var ops op.Ops
	for {
		event := window.Event()
		fileExplorer.ListenEvents(event)
		switch e := event.(type) {
		case app.DestroyEvent:
			cancelWindow()
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			m.applyUIScale(&gtx)
			m.drainActionResults()
			m.handleLiveRefresh(windowCtx, window, gtx)
			m.handleInput(windowCtx, window, gtx)
			if m.closeRequested {
				window.Perform(system.ActionClose)
				m.closeRequested = false
			}
			m.layout(gtx)
			e.Frame(gtx.Ops)
		}
	}
}

func (m *model) applyUIScale(gtx *layout.Context) {
	dpScale := gtx.Metric.PxPerDp
	if dpScale <= 0 || math.IsNaN(float64(dpScale)) || math.IsInf(float64(dpScale), 0) {
		dpScale = 1
	}
	spScale := gtx.Metric.PxPerSp
	if spScale <= 0 || math.IsNaN(float64(spScale)) || math.IsInf(float64(spScale), 0) {
		spScale = dpScale
	}
	m.deviceDPScale = dpScale
	m.deviceSPScale = spScale
	scale := m.uiScaleValue()
	gtx.Metric.PxPerDp = dpScale * scale
	gtx.Metric.PxPerSp = spScale * scale
}

func (m *model) uiScaleValue() float32 {
	if m.uiScale < minUIScale || m.uiScale > maxUIScale {
		return 1
	}
	return m.uiScale
}

func (m *model) ui(value int) int {
	scaled := int(float32(value)*m.uiScaleValue()*m.deviceDPScaleValue() + 0.5)
	if scaled < 1 {
		return 1
	}
	return scaled
}

func (m *model) deviceDPScaleValue() float32 {
	if m.deviceDPScale <= 0 || math.IsNaN(float64(m.deviceDPScale)) || math.IsInf(float64(m.deviceDPScale), 0) {
		return 1
	}
	return m.deviceDPScale
}

func (m *model) deviceSPScaleValue() float32 {
	if m.deviceSPScale <= 0 || math.IsNaN(float64(m.deviceSPScale)) || math.IsInf(float64(m.deviceSPScale), 0) {
		return m.deviceDPScaleValue()
	}
	return m.deviceSPScale
}

func (m *model) handleInput(ctx context.Context, window *app.Window, gtx layout.Context) {
	if m.cfg.ClientChrome {
		if m.chromeMin.Clicked(gtx) {
			window.Perform(system.ActionMinimize)
		}
		if m.chromeMax.Clicked(gtx) {
			window.Perform(system.ActionMaximize)
		}
		if m.chromeClose.Clicked(gtx) {
			window.Perform(system.ActionClose)
		}
	}
	if m.handleRestoreDialogInput(ctx, window, gtx) {
		return
	}
	if m.handleMoveDialogInput(ctx, window, gtx) {
		return
	}
	if m.handleTagDialogInput(ctx, window, gtx) {
		return
	}
	if m.handleConfirmInput(ctx, window, gtx) {
		return
	}
	for _, item := range navItems {
		if m.nav[item].Clicked(gtx) {
			m.activeNav = item
		}
	}
	if m.reload.Clicked(gtx) {
		m.startReload(ctx, window)
	}
	if m.importBtn.Clicked(gtx) {
		m.startControllerAction(ctx, window, "importing documents", true, func(ctx context.Context) (string, error) {
			return m.controller.ImportWithDialog(ctx)
		})
	}
	if m.onboardingImport.Clicked(gtx) {
		m.startControllerAction(ctx, window, "importing documents", true, func(ctx context.Context) (string, error) {
			return m.controller.ImportWithDialog(ctx)
		})
	}
	if m.emptyClear.Clicked(gtx) {
		m.search.SetText("")
		m.filterTag = ""
		m.ensureSelection()
		m.status = "Filters cleared"
	}
	if m.docsImport.Clicked(gtx) {
		m.startControllerAction(ctx, window, "importing documents", true, func(ctx context.Context) (string, error) {
			return m.controller.ImportWithDialog(ctx)
		})
	}
	if m.openBtn.Clicked(gtx) {
		if !m.requireSelection("open") {
			return
		}
		m.startControllerAction(ctx, window, "opening document", false, func(ctx context.Context) (string, error) {
			return m.controller.OpenDocument(ctx, m.selected)
		})
	}
	if m.exportBtn.Clicked(gtx) {
		if !m.requireSelection("export") {
			return
		}
		m.startControllerAction(ctx, window, "exporting document", false, func(ctx context.Context) (string, error) {
			return m.controller.ExportDocument(ctx, m.selected, "")
		})
	}
	if m.tagBtn.Clicked(gtx) {
		if !m.requireSelection("tag") {
			return
		}
		m.openTagDialog()
	}
	if m.deleteBtn.Clicked(gtx) {
		m.requestDelete(ctx, window)
	}
	if m.backupBtn.Clicked(gtx) {
		m.startControllerAction(ctx, window, "creating backup", true, func(ctx context.Context) (string, error) {
			return m.controller.CreateBackup(ctx)
		})
	}
	if m.doctorBtn.Clicked(gtx) {
		m.startDoctor(ctx, window)
	}
	if m.centerBtn.Clicked(gtx) {
		m.centerBoard()
	}
	if m.zoomOutBtn.Clicked(gtx) {
		m.setZoomPreference(m.board.Zoom / 1.12)
	}
	if m.zoomInBtn.Clicked(gtx) {
		m.setZoomPreference(m.board.Zoom * 1.12)
	}
	if m.restoreBtn.Clicked(gtx) {
		m.openRestoreDialog("")
	}
	if m.openBackups.Clicked(gtx) {
		m.startControllerAction(ctx, window, "opening backup directory", false, func(ctx context.Context) (string, error) {
			return m.controller.OpenBackupDirectory(ctx)
		})
	}
	if m.aboutGitHub.Clicked(gtx) {
		m.startControllerAction(ctx, window, "opening GitHub", false, func(ctx context.Context) (string, error) {
			return m.controller.OpenExternal(ctx, "https://github.com/Tunahanyrd/koru")
		})
	}
	if m.aboutLinkedIn.Clicked(gtx) {
		m.startControllerAction(ctx, window, "opening LinkedIn", false, func(ctx context.Context) (string, error) {
			return m.controller.OpenExternal(ctx, "https://www.linkedin.com/in/tunahanyrd")
		})
	}
	if m.aboutInstagram.Clicked(gtx) {
		m.startControllerAction(ctx, window, "opening Instagram", false, func(ctx context.Context) (string, error) {
			return m.controller.OpenExternal(ctx, "https://www.instagram.com/btdrws")
		})
	}
	if m.activeNav == navBackups {
		for _, backup := range m.snapshot.Backups {
			if click := m.backupDel[backup.Path]; click != nil && click.Clicked(gtx) {
				m.openBackupDeleteConfirm(backup.Path)
			}
		}
	}
	m.handleSettingsInput(ctx, window, gtx)
	m.handleTrashTableInput(ctx, window, gtx)
	for tagName, click := range m.tagClicks {
		if click.Clicked(gtx) {
			m.filterTag = tagName
			m.activeNav = navBoard
			m.ensureSelection()
			m.status = fmt.Sprintf("filter tag %s", tagName)
		}
	}
	m.handleDocumentTableInput(ctx, window, gtx)
	if m.detailsBtn.Clicked(gtx) {
		m.showDetails = !m.showDetails
		if m.showDetails {
			m.status = "details shown"
		} else {
			m.status = "preview shown"
		}
	}
	if m.inspectDel.Clicked(gtx) {
		m.requestDelete(ctx, window)
	}

	for {
		ev, ok := m.search.Update(gtx)
		if !ok {
			break
		}
		switch ev.(type) {
		case widget.ChangeEvent:
			m.ensureSelection()
		case widget.SubmitEvent:
			m.ensureSelection()
		}
	}

	for {
		ev, ok := m.command.Update(gtx)
		if !ok {
			break
		}
		if _, ok := ev.(widget.SubmitEvent); ok {
			input := m.command.Text()
			m.commandOpen = false
			m.commandHelp = false
			gtx.Execute(key.FocusCmd{Tag: nil})
			m.executeCommand(ctx, window, input)
		}
	}

	m.handleBoardPointer(ctx, window, gtx)
	m.handleFileDrop(ctx, window, gtx)
	m.handleKeyboard(ctx, window, gtx)
}

func (m *model) requireSelection(action string) bool {
	if m.selected <= 0 {
		m.errText = "select a document before " + action
		m.status = m.errText
		return false
	}
	m.errText = ""
	return true
}

func (m *model) handleKeyboard(ctx context.Context, window *app.Window, gtx layout.Context) {
	textFocused := gtx.Focused(&m.search) || gtx.Focused(&m.command)
	for {
		ev, ok := gtx.Event(
			key.Filter{Name: key.NameEscape},
			key.Filter{Name: "R", Required: key.ModCtrl},
			key.Filter{Name: key.NameLeftArrow},
			key.Filter{Name: key.NameRightArrow},
			key.Filter{Name: key.NameUpArrow},
			key.Filter{Name: key.NameDownArrow},
			key.Filter{Name: "H"},
			key.Filter{Name: "J"},
			key.Filter{Name: "K"},
			key.Filter{Name: "L"},
			key.Filter{Name: ":"},
			key.Filter{Name: "/"},
			key.Filter{Name: "+"},
			key.Filter{Name: "-"},
		)
		if !ok {
			break
		}
		keyEvent, ok := ev.(key.Event)
		if !ok || keyEvent.State != key.Press {
			continue
		}
		switch keyEvent.Name {
		case key.NameEscape:
			if m.commandOpen {
				m.commandOpen = false
				m.commandHelp = false
			}
			gtx.Execute(key.FocusCmd{Tag: nil})
		case "R":
			if !textFocused {
				m.startReload(ctx, window)
			}
		case ":":
			if !textFocused {
				m.commandOpen = true
				m.command.SetText("")
				m.commandHelp = true
				m.focusCmd = true
			}
		case "/":
			if !gtx.Focused(&m.command) && m.showSearchToolbar() {
				m.focusSearch = true
			}
		case "+":
			if !textFocused {
				m.zoomBy(1.12)
			}
		case "-":
			if !textFocused {
				m.zoomBy(1 / 1.12)
			}
		case key.NameLeftArrow:
			m.handleDirectionalKey(keyEvent.Modifiers, -1, 0)
		case key.NameRightArrow:
			m.handleDirectionalKey(keyEvent.Modifiers, 1, 0)
		case key.NameUpArrow:
			m.handleDirectionalKey(keyEvent.Modifiers, 0, -1)
		case key.NameDownArrow:
			m.handleDirectionalKey(keyEvent.Modifiers, 0, 1)
		case "H":
			if !textFocused {
				m.handleDirectionalKey(keyEvent.Modifiers, -1, 0)
			}
		case "J":
			if !textFocused {
				m.handleDirectionalKey(keyEvent.Modifiers, 0, 1)
			}
		case "K":
			if !textFocused {
				m.handleDirectionalKey(keyEvent.Modifiers, 0, -1)
			}
		case "L":
			if !textFocused {
				m.handleDirectionalKey(keyEvent.Modifiers, 1, 0)
			}
		}
	}
}

func (m *model) handleDirectionalKey(mods key.Modifiers, dx, dy int) {
	if mods.Contain(key.ModShift) || mods.Contain(key.ModAlt) {
		m.board.ViewportX += float32(dx * 64)
		m.board.ViewportY += float32(dy * 64)
		return
	}
	if id, ok := nearbyNode(m.lastNodes, m.selected, dx, dy); ok {
		m.selected = id
		m.status = fmt.Sprintf("selected document %d", id)
	}
}

func (m *model) handleBoardPointer(ctx context.Context, window *app.Window, gtx layout.Context) {
	if m.activeNav != navBoard {
		m.board.Drag = dragState{}
		return
	}
	for {
		ev, ok := gtx.Event(pointer.Filter{
			Target:  &m.boardTag,
			Kinds:   pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel | pointer.Scroll,
			ScrollX: pointer.ScrollRange{Min: -10000, Max: 10000},
			ScrollY: pointer.ScrollRange{Min: -10000, Max: 10000},
		})
		if !ok {
			break
		}
		pointerEvent, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		screen := image.Pt(int(pointerEvent.Position.X), int(pointerEvent.Position.Y))
		switch pointerEvent.Kind {
		case pointer.Press:
			if !m.boardPointerInside(screen) {
				continue
			}
			boardPoint := m.screenToBoard(screen)
			id, ok := hitboxAt(hitboxesFromNodes(m.lastNodes), boardPoint)
			if !ok {
				m.board.Drag = startDrag(0, uint16(pointerEvent.PointerID), screen, float64(m.board.ViewportX), float64(m.board.ViewportY))
				gtx.Execute(pointer.GrabCmd{Tag: &m.boardTag, ID: pointerEvent.PointerID})
				continue
			}
			m.selected = id
			m.status = fmt.Sprintf("selected document %d", id)
			if m.board.Layout != layoutFree {
				m.board.Layout = layoutFree
				m.persistPreferences("layout free saved")
			}
			x, y, ok := m.nodePosition(id)
			if !ok {
				continue
			}
			m.board.Drag = startDrag(id, uint16(pointerEvent.PointerID), screen, x, y)
			gtx.Execute(pointer.GrabCmd{Tag: &m.boardTag, ID: pointerEvent.PointerID})
		case pointer.Drag:
			if !m.board.Drag.Active || m.board.Drag.PointerID != uint16(pointerEvent.PointerID) {
				continue
			}
			drag, x, y := updateDrag(m.board.Drag, screen, m.boardScreenScaleValue())
			m.board.Drag = drag
			if drag.DocumentID == 0 {
				m.board.ViewportX = float32(2*drag.StartX - x)
				m.board.ViewportY = float32(2*drag.StartY - y)
				continue
			}
			m.setCardPosition(drag.DocumentID, x, y)
		case pointer.Release, pointer.Cancel:
			if !m.board.Drag.Active || m.board.Drag.PointerID != uint16(pointerEvent.PointerID) {
				continue
			}
			docID, moved := finishDrag(m.board.Drag)
			m.board.Drag = dragState{}
			if moved {
				if docID == 0 {
					m.status = "board panned"
					continue
				}
				card, ok := m.cardByID(docID)
				if ok {
					node := card.Node
					m.startControllerAction(ctx, window, "saving board position", false, func(ctx context.Context) (string, error) {
						return m.controller.SaveBoardNode(ctx, node)
					})
				}
			}
		case pointer.Scroll:
			if !m.boardPointerInside(screen) {
				continue
			}
			if pointerEvent.Modifiers.Contain(key.ModCtrl) {
				if pointerEvent.Scroll.Y > 0 {
					m.zoomBy(1 / 1.08)
				} else if pointerEvent.Scroll.Y < 0 {
					m.zoomBy(1.08)
				}
				continue
			}
			scale := m.boardScreenScaleValue()
			m.board.ViewportX -= pointerEvent.Scroll.X / scale
			m.board.ViewportY -= pointerEvent.Scroll.Y / scale
		}
	}
}

func (m *model) handleFileDrop(ctx context.Context, window *app.Window, gtx layout.Context) {
	for _, mimeType := range []string{
		"text/uri-list",
		"x-special/gnome-copied-files",
		"text/plain",
		"text/plain;charset=utf-8",
		"text/plain;charset=utf8",
		"application/text",
		"UTF8_STRING",
		"TEXT",
		"STRING",
		"file",
	} {
		for {
			ev, ok := gtx.Event(transfer.TargetFilter{Target: &m.dropTag, Type: mimeType})
			if !ok {
				break
			}
			switch ev := ev.(type) {
			case transfer.InitiateEvent:
				m.beginDropFeedback(gtx.Now, mimeType)
				m.status = "drop files to import"
			case transfer.DataEvent:
				m.endDropFeedback(gtx.Now)
				reader := ev.Open()
				data, err := io.ReadAll(reader)
				_ = reader.Close()
				if err != nil {
					m.errText = err.Error()
					continue
				}
				paths := parseDroppedPaths(ev.Type, string(data))
				if len(paths) == 0 {
					m.status = "drop did not contain file paths"
					continue
				}
				m.startControllerAction(ctx, window, "importing dropped files", true, func(ctx context.Context) (string, error) {
					return m.controller.ImportFiles(ctx, paths)
				})
			case transfer.CancelEvent:
				m.endDropFeedback(gtx.Now)
				if m.status == "drop files to import" {
					m.status = "drop canceled"
				}
			}
		}
	}
}

func (m *model) addFileDropTarget(gtx layout.Context, rect image.Rectangle) {
	stack := clip.Rect(rect).Push(gtx.Ops)
	event.Op(gtx.Ops, &m.dropTag)
	stack.Pop()
}

func (m *model) executeCommand(ctx context.Context, window *app.Window, input string) {
	cmd, err := parseCommandLine(input)
	if err != nil {
		if !errors.Is(err, ErrEmptyCommand) {
			m.errText = err.Error()
		}
		return
	}
	m.errText = ""

	switch cmd.Name {
	case "import":
		if len(cmd.Args) == 0 {
			m.startControllerAction(ctx, window, "importing documents", true, func(ctx context.Context) (string, error) {
				return m.controller.ImportWithDialog(ctx)
			})
			return
		}
		paths := cmd.Args
		m.startControllerAction(ctx, window, "importing documents", true, func(ctx context.Context) (string, error) {
			return m.controller.ImportFiles(ctx, paths)
		})
	case "search":
		query := joinedArgs(cmd.Args)
		m.search.SetText(query)
		m.ensureSelection()
		m.status = "search " + query
	case "tag":
		tag := joinedArgs(cmd.Args)
		if tag == "" {
			if !m.requireSelection("tag") {
				return
			}
			m.openTagDialog()
			return
		}
		m.startControllerAction(ctx, window, "tagging document", true, func(ctx context.Context) (string, error) {
			return m.controller.AddTag(ctx, m.selected, tag)
		})
	case "open":
		m.startControllerAction(ctx, window, "opening document", false, func(ctx context.Context) (string, error) {
			return m.controller.OpenDocument(ctx, m.selected)
		})
	case "export":
		dir := joinedArgs(cmd.Args)
		m.startControllerAction(ctx, window, "exporting document", false, func(ctx context.Context) (string, error) {
			return m.controller.ExportDocument(ctx, m.selected, dir)
		})
	case "delete":
		m.requestDelete(ctx, window)
	case "backup":
		m.startControllerAction(ctx, window, "creating backup", true, func(ctx context.Context) (string, error) {
			return m.controller.CreateBackup(ctx)
		})
	case "restore":
		if len(cmd.Args) >= 2 {
			backupPath := cmd.Args[0]
			targetDir := joinedArgs(cmd.Args[1:])
			m.startRestoreBackup(ctx, window, backupPath, targetDir, false)
			return
		}
		m.openRestoreDialog("")
	case "move-data":
		targetDir := joinedArgs(cmd.Args)
		if targetDir == "" {
			m.openMoveDataDialog()
			return
		}
		m.openMoveDataDirectoryConfirm(targetDir)
	case "doctor":
		m.startDoctor(ctx, window)
	case "layout":
		if len(cmd.Args) != 1 {
			m.errText = "usage: layout free|auto|cluster|radial|inbox"
			return
		}
		mode := layoutMode(strings.ToLower(cmd.Args[0]))
		switch mode {
		case layoutFree, layoutAuto, layoutCluster, layoutRadial, layoutInbox:
			m.setLayoutPreference(mode)
		default:
			m.errText = "usage: layout free|auto|cluster|radial|inbox"
		}
	case "filter":
		if len(cmd.Args) >= 2 && strings.ToLower(cmd.Args[0]) == "tag" {
			m.filterTag = document.NormalizeTagName(joinedArgs(cmd.Args[1:]))
			m.ensureSelection()
			m.status = "filter tag " + m.filterTag
			return
		}
		m.errText = "usage: filter tag <tag>"
	case "clear":
		m.clearFilters()
		m.persistPreferences("cleared board filters")
	case "help":
		m.commandOpen = true
		m.commandHelp = true
		m.focusCmd = true
		m.status = "command help"
	case "quit":
		m.closeRequested = true
	default:
		m.errText = "unknown command: " + cmd.Name
	}
}

func (m *model) startReload(ctx context.Context, window *app.Window) {
	m.startAction(ctx, window, "reloading workspace", func(ctx context.Context) actionResult {
		snapshot, err := LoadSnapshot(ctx, m.cfg)
		if err != nil {
			return actionResult{Err: err}
		}
		return actionResult{Message: fmt.Sprintf("reloaded %d documents", len(snapshot.Documents)), Snapshot: &snapshot}
	})
}

func (m *model) requestDelete(ctx context.Context, window *app.Window) {
	if !m.requireSelection("delete") {
		return
	}
	m.openDeleteConfirm()
}

func (m *model) handleDocumentTableInput(ctx context.Context, window *app.Window, gtx layout.Context) {
	if m.activeNav != navDocs {
		return
	}
	for _, card := range m.snapshot.Documents {
		id := card.Document.ID
		if click := m.docRows[id]; click != nil && click.Clicked(gtx) {
			m.selected = id
			m.status = fmt.Sprintf("selected document %d", id)
		}
		if click := m.docTagBtns[id]; click != nil && click.Clicked(gtx) {
			m.selected = id
			m.openTagDialog()
		}
		if click := m.docOCRBtns[id]; click != nil && click.Clicked(gtx) {
			m.selected = id
			if !documentOCRable(card.Document) {
				m.status = "OCR is only available for PDF and image documents"
				continue
			}
			m.startControllerAction(ctx, window, "queueing OCR", true, func(ctx context.Context) (string, error) {
				return m.controller.QueueOCR(ctx, id)
			})
		}
	}
}

func (m *model) handleTrashTableInput(ctx context.Context, window *app.Window, gtx layout.Context) {
	if m.activeNav != navTrash {
		return
	}
	for _, card := range m.snapshot.Trash {
		id := card.Document.ID
		if click := m.trashRows[id]; click != nil && click.Clicked(gtx) {
			m.selected = id
			m.status = fmt.Sprintf("trashed document %d: %s", id, card.Document.DisplayName)
		}
		if click := m.trashRestore[id]; click != nil && click.Clicked(gtx) {
			m.startControllerAction(ctx, window, "restoring document", true, func(ctx context.Context) (string, error) {
				return m.controller.RestoreDocument(ctx, id)
			})
		}
		if click := m.trashDelete[id]; click != nil && click.Clicked(gtx) {
			m.openPermanentDeleteConfirm(id)
		}
	}
}

func (m *model) openRestoreDialog(backupPath string) {
	m.ensureRestoreClickables()
	if strings.TrimSpace(backupPath) == "" && len(m.snapshot.Backups) > 0 {
		backupPath = m.snapshot.Backups[0].Path
	}
	m.restore.Open = true
	m.restore.BackupPath = backupPath
	m.restore.Target.SetText(defaultRestoreTarget(m.controller.now()))
	m.commandOpen = false
	m.commandHelp = false
	m.errText = ""
	m.status = "restore backup"
}

func (m *model) ensureRestoreClickables() {
	if m.restore.BackupClicks == nil {
		m.restore.BackupClicks = make(map[string]*widget.Clickable)
	}
	for _, backup := range m.snapshot.Backups {
		if _, ok := m.restore.BackupClicks[backup.Path]; !ok {
			m.restore.BackupClicks[backup.Path] = new(widget.Clickable)
		}
	}
}

func defaultRestoreTarget(now time.Time) string {
	name := "koru-restore-" + now.Format("20060102-150405")
	if home, err := os.UserHomeDir(); err == nil && strings.TrimSpace(home) != "" {
		return uniqueRestoreTarget(filepath.Join(home, name))
	}
	return uniqueRestoreTarget(filepath.Join(os.TempDir(), name))
}

func uniqueRestoreTarget(base string) string {
	base = filepath.Clean(base)
	if _, err := os.Stat(base); os.IsNotExist(err) {
		return base
	}
	for i := 2; i < 100; i++ {
		candidate := fmt.Sprintf("%s-%d", base, i)
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
	return fmt.Sprintf("%s-%d", base, time.Now().UnixNano())
}

func (m *model) handleRestoreDialogInput(ctx context.Context, window *app.Window, gtx layout.Context) bool {
	if !m.restore.Open {
		return false
	}
	for {
		ev, ok := gtx.Event(
			key.Filter{Name: key.NameEscape},
			key.Filter{Name: key.NameReturn},
			key.Filter{Name: key.NameEnter},
		)
		if !ok {
			break
		}
		keyEvent, ok := ev.(key.Event)
		if !ok || keyEvent.State != key.Press {
			continue
		}
		switch keyEvent.Name {
		case key.NameEscape:
			m.closeRestoreDialog("restore canceled")
			return true
		case key.NameReturn, key.NameEnter:
			m.submitRestoreDialog(ctx, window)
			return true
		}
	}
	for {
		ev, ok := m.restore.Target.Update(gtx)
		if !ok {
			break
		}
		if _, ok := ev.(widget.SubmitEvent); ok {
			m.submitRestoreDialog(ctx, window)
			return true
		}
	}
	for path, click := range m.restore.BackupClicks {
		if click.Clicked(gtx) {
			m.restore.BackupPath = path
			m.errText = ""
			return true
		}
	}
	if m.restore.Cancel.Clicked(gtx) {
		m.closeRestoreDialog("restore canceled")
		return true
	}
	if m.restore.Confirm.Clicked(gtx) {
		m.submitRestoreDialog(ctx, window)
		return true
	}
	return true
}

func (m *model) closeRestoreDialog(status string) {
	m.restore.Open = false
	m.restore.BackupPath = ""
	m.restore.Target.SetText("")
	m.errText = ""
	m.status = status
}

func (m *model) submitRestoreDialog(ctx context.Context, window *app.Window) {
	backupPath := strings.TrimSpace(m.restore.BackupPath)
	targetDir := strings.TrimSpace(m.restore.Target.Text())
	if backupPath == "" {
		m.errText = "select a backup archive"
		return
	}
	if targetDir == "" {
		m.errText = "target folder is required"
		return
	}
	m.closeRestoreDialog("restoring backup...")
	m.startRestoreBackup(ctx, window, backupPath, targetDir, false)
}

func (m *model) startRestoreBackup(ctx context.Context, window *app.Window, backupPath, targetDir string, force bool) {
	m.startAction(ctx, window, "restoring backup", func(ctx context.Context) actionResult {
		message, err := m.controller.RestoreBackup(ctx, backupPath, targetDir, force)
		if err != nil {
			return actionResult{Err: err}
		}
		snapshot, err := LoadSnapshot(ctx, Config{DataDir: targetDir})
		if err != nil {
			return actionResult{Err: err}
		}
		return actionResult{Message: message, Snapshot: &snapshot, DataDir: targetDir}
	})
}

func (m *model) openMoveDataDialog() {
	m.moveDialog.Open = true
	m.moveDialog.Target.SetText(defaultMoveDataTarget(m.snapshot.DataDir))
	m.commandOpen = false
	m.commandHelp = false
	m.errText = ""
	m.status = "move data directory"
}

func defaultMoveDataTarget(current string) string {
	current = strings.TrimSpace(current)
	if current == "" {
		current = ".koru"
	}
	abs, err := filepath.Abs(current)
	if err != nil {
		return current + "-moved"
	}
	return abs + "-moved"
}

func (m *model) handleMoveDialogInput(ctx context.Context, window *app.Window, gtx layout.Context) bool {
	if !m.moveDialog.Open {
		return false
	}
	for {
		ev, ok := gtx.Event(
			key.Filter{Name: key.NameEscape},
			key.Filter{Name: key.NameReturn},
			key.Filter{Name: key.NameEnter},
		)
		if !ok {
			break
		}
		keyEvent, ok := ev.(key.Event)
		if !ok || keyEvent.State != key.Press {
			continue
		}
		switch keyEvent.Name {
		case key.NameEscape:
			m.closeMoveDataDialog("move canceled")
			return true
		case key.NameReturn, key.NameEnter:
			m.submitMoveDataDialog()
			return true
		}
	}
	for {
		ev, ok := m.moveDialog.Target.Update(gtx)
		if !ok {
			break
		}
		if _, ok := ev.(widget.SubmitEvent); ok {
			m.submitMoveDataDialog()
			return true
		}
	}
	if m.moveDialog.Cancel.Clicked(gtx) {
		m.closeMoveDataDialog("move canceled")
		return true
	}
	if m.moveDialog.Confirm.Clicked(gtx) {
		m.submitMoveDataDialog()
		return true
	}
	return true
}

func (m *model) closeMoveDataDialog(status string) {
	m.moveDialog.Open = false
	m.moveDialog.Target.SetText("")
	m.errText = ""
	m.status = status
}

func (m *model) submitMoveDataDialog() {
	targetDir := strings.TrimSpace(m.moveDialog.Target.Text())
	if targetDir == "" {
		m.errText = "target folder is required"
		return
	}
	m.moveDialog.Open = false
	m.errText = ""
	m.openMoveDataDirectoryConfirm(targetDir)
}

func (m *model) openTagDialog() {
	m.ensureTagDialogClickables()
	m.tagDialog.Open = true
	m.tagDialog.DocumentID = m.selected
	m.tagDialog.Editor.SetText("")
	m.commandOpen = false
	m.commandHelp = false
	m.errText = ""
	m.status = "add tag"
}

func (m *model) handleTagDialogInput(ctx context.Context, window *app.Window, gtx layout.Context) bool {
	if !m.tagDialog.Open {
		return false
	}
	for {
		ev, ok := gtx.Event(
			key.Filter{Name: key.NameEscape},
			key.Filter{Name: key.NameReturn},
			key.Filter{Name: key.NameEnter},
		)
		if !ok {
			break
		}
		keyEvent, ok := ev.(key.Event)
		if !ok || keyEvent.State != key.Press {
			continue
		}
		switch keyEvent.Name {
		case key.NameEscape:
			m.closeTagDialog("tag canceled")
			return true
		case key.NameReturn, key.NameEnter:
			m.submitTagDialog(ctx, window)
			return true
		}
	}
	for {
		ev, ok := m.tagDialog.Editor.Update(gtx)
		if !ok {
			break
		}
		if _, ok := ev.(widget.SubmitEvent); ok {
			m.submitTagDialog(ctx, window)
			return true
		}
	}
	if m.tagDialog.Cancel.Clicked(gtx) {
		m.closeTagDialog("tag canceled")
		return true
	}
	if m.tagDialog.Confirm.Clicked(gtx) {
		m.submitTagDialog(ctx, window)
		return true
	}
	for tag, click := range m.tagDialog.Suggestions {
		if click.Clicked(gtx) {
			m.submitTagValue(ctx, window, tag)
			return true
		}
	}
	for tag, click := range m.tagDialog.Removals {
		if click.Clicked(gtx) {
			m.removeTagValue(ctx, window, tag)
			return true
		}
	}
	return true
}

func (m *model) closeTagDialog(status string) {
	m.tagDialog.Open = false
	m.tagDialog.DocumentID = 0
	m.tagDialog.Editor.SetText("")
	m.errText = ""
	m.status = status
}

func (m *model) submitTagDialog(ctx context.Context, window *app.Window) {
	m.submitTagValue(ctx, window, m.tagDialog.Editor.Text())
}

func (m *model) submitTagValue(ctx context.Context, window *app.Window, value string) {
	tag := strings.TrimSpace(value)
	documentID := m.tagDialog.DocumentID
	if tag == "" {
		m.errText = "tag name is required"
		return
	}
	m.closeTagDialog("tagging document...")
	m.startControllerAction(ctx, window, "tagging document", true, func(ctx context.Context) (string, error) {
		return m.controller.AddTag(ctx, documentID, tag)
	})
}

func (m *model) removeTagValue(ctx context.Context, window *app.Window, value string) {
	tag := document.NormalizeTagName(value)
	documentID := m.tagDialog.DocumentID
	if tag == "" {
		m.errText = "tag name is required"
		return
	}
	m.closeTagDialog("removing tag...")
	m.startControllerAction(ctx, window, "removing tag", true, func(ctx context.Context) (string, error) {
		return m.controller.RemoveTag(ctx, documentID, tag)
	})
}

func (m *model) openDeleteConfirm() {
	m.confirm.DeleteOpen = true
	m.confirm.PermanentDeleteOpen = false
	m.confirm.BackupDeleteOpen = false
	m.confirm.MoveDataOpen = false
	m.confirm.DocumentID = m.selected
	m.confirm.BackupPath = ""
	m.confirm.MoveTarget = ""
	m.commandOpen = false
	m.commandHelp = false
	m.errText = ""
	if card, ok := m.cardByID(m.selected); ok {
		m.status = "confirm delete " + card.Document.DisplayName
		return
	}
	m.status = fmt.Sprintf("confirm delete document %d", m.selected)
}

func (m *model) openPermanentDeleteConfirm(documentID int64) {
	if documentID <= 0 {
		return
	}
	m.confirm.DeleteOpen = false
	m.confirm.PermanentDeleteOpen = true
	m.confirm.BackupDeleteOpen = false
	m.confirm.MoveDataOpen = false
	m.confirm.DocumentID = documentID
	m.confirm.BackupPath = ""
	m.confirm.MoveTarget = ""
	m.commandOpen = false
	m.commandHelp = false
	m.errText = ""
	if card, ok := m.trashCardByID(documentID); ok {
		m.status = "confirm permanent delete " + card.Document.DisplayName
		return
	}
	m.status = fmt.Sprintf("confirm permanent delete document %d", documentID)
}

func (m *model) openBackupDeleteConfirm(path string) {
	path = strings.TrimSpace(path)
	if path == "" {
		return
	}
	m.confirm.DeleteOpen = false
	m.confirm.PermanentDeleteOpen = false
	m.confirm.BackupDeleteOpen = true
	m.confirm.MoveDataOpen = false
	m.confirm.DocumentID = 0
	m.confirm.BackupPath = path
	m.confirm.MoveTarget = ""
	m.commandOpen = false
	m.commandHelp = false
	m.errText = ""
	m.status = "confirm backup delete " + filepath.Base(path)
}

func (m *model) openMoveDataDirectoryConfirm(targetDir string) {
	m.confirm.DeleteOpen = false
	m.confirm.PermanentDeleteOpen = false
	m.confirm.BackupDeleteOpen = false
	m.confirm.MoveDataOpen = true
	m.confirm.DocumentID = 0
	m.confirm.BackupPath = ""
	m.confirm.MoveTarget = strings.TrimSpace(targetDir)
	m.commandOpen = false
	m.commandHelp = false
	m.errText = ""
	m.status = "confirm data directory move"
}

func (m *model) handleConfirmInput(ctx context.Context, window *app.Window, gtx layout.Context) bool {
	if !m.confirm.DeleteOpen && !m.confirm.PermanentDeleteOpen && !m.confirm.BackupDeleteOpen && !m.confirm.MoveDataOpen {
		return false
	}
	for {
		ev, ok := gtx.Event(
			key.Filter{Name: key.NameEscape},
			key.Filter{Name: key.NameReturn},
			key.Filter{Name: key.NameEnter},
		)
		if !ok {
			break
		}
		keyEvent, ok := ev.(key.Event)
		if !ok || keyEvent.State != key.Press {
			continue
		}
		switch keyEvent.Name {
		case key.NameEscape:
			m.cancelConfirm()
			return true
		case key.NameReturn, key.NameEnter:
			if m.confirm.MoveDataOpen {
				m.confirmAction(ctx, window)
			} else {
				m.status = "click the confirm button to delete"
			}
			return true
		}
	}
	if m.confirm.Cancel.Clicked(gtx) {
		m.cancelConfirm()
		return true
	}
	if m.confirm.Confirm.Clicked(gtx) {
		m.confirmAction(ctx, window)
		return true
	}
	return true
}

func (m *model) cancelConfirm() {
	if m.confirm.MoveDataOpen {
		m.status = "data directory move canceled"
	} else if m.confirm.PermanentDeleteOpen {
		m.status = "permanent delete canceled"
	} else if m.confirm.BackupDeleteOpen {
		m.status = "backup delete canceled"
	} else {
		m.status = "delete canceled"
	}
	m.confirm.DeleteOpen = false
	m.confirm.PermanentDeleteOpen = false
	m.confirm.BackupDeleteOpen = false
	m.confirm.MoveDataOpen = false
	m.confirm.DocumentID = 0
	m.confirm.BackupPath = ""
	m.confirm.MoveTarget = ""
}

func (m *model) confirmAction(ctx context.Context, window *app.Window) {
	if m.confirm.MoveDataOpen {
		targetDir := m.confirm.MoveTarget
		m.confirm.DeleteOpen = false
		m.confirm.PermanentDeleteOpen = false
		m.confirm.BackupDeleteOpen = false
		m.confirm.MoveDataOpen = false
		m.confirm.DocumentID = 0
		m.confirm.BackupPath = ""
		m.confirm.MoveTarget = ""
		m.startDataDirectoryMoveTo(ctx, window, targetDir)
		return
	}
	if m.confirm.BackupDeleteOpen {
		backupPath := m.confirm.BackupPath
		m.confirm.DeleteOpen = false
		m.confirm.PermanentDeleteOpen = false
		m.confirm.BackupDeleteOpen = false
		m.confirm.MoveDataOpen = false
		m.confirm.DocumentID = 0
		m.confirm.BackupPath = ""
		m.confirm.MoveTarget = ""
		m.startAction(ctx, window, "deleting backup", func(ctx context.Context) actionResult {
			message, err := m.controller.DeleteBackup(ctx, backupPath)
			if err != nil {
				return actionResult{Err: err}
			}
			snapshot, err := LoadSnapshot(ctx, m.cfg)
			if err != nil {
				return actionResult{Err: err}
			}
			return actionResult{Message: message, Snapshot: &snapshot}
		})
		return
	}
	documentID := m.confirm.DocumentID
	permanent := m.confirm.PermanentDeleteOpen
	m.confirm.DeleteOpen = false
	m.confirm.PermanentDeleteOpen = false
	m.confirm.BackupDeleteOpen = false
	m.confirm.MoveDataOpen = false
	m.confirm.DocumentID = 0
	m.confirm.BackupPath = ""
	m.confirm.MoveTarget = ""
	if permanent {
		m.startControllerAction(ctx, window, "permanently deleting document", true, func(ctx context.Context) (string, error) {
			return m.controller.PermanentlyDeleteDocument(ctx, documentID)
		})
		return
	}
	m.startControllerAction(ctx, window, "deleting document", true, func(ctx context.Context) (string, error) {
		return m.controller.DeleteDocumentConfirmed(ctx, documentID)
	})
}

func (m *model) startDoctor(ctx context.Context, window *app.Window) {
	m.startAction(ctx, window, "running doctor", func(ctx context.Context) actionResult {
		report, message, err := m.controller.RunDoctor(ctx)
		if err != nil {
			return actionResult{Err: err}
		}
		snapshot, err := LoadSnapshot(ctx, m.cfg)
		if err != nil {
			return actionResult{Err: err}
		}
		return actionResult{Message: message, Snapshot: &snapshot, Health: &report}
	})
}

func (m *model) startControllerAction(ctx context.Context, window *app.Window, label string, reload bool, fn func(context.Context) (string, error)) {
	m.startAction(ctx, window, label, func(ctx context.Context) actionResult {
		message, err := fn(ctx)
		if err != nil {
			return actionResult{Err: err}
		}
		result := actionResult{Message: message}
		if reload {
			snapshot, err := LoadSnapshot(ctx, m.cfg)
			if err != nil {
				return actionResult{Err: err}
			}
			result.Snapshot = &snapshot
		}
		return result
	})
}

func (m *model) startAction(ctx context.Context, window *app.Window, label string, fn func(context.Context) actionResult) {
	if m.busy {
		m.status = "busy: " + label
		return
	}
	m.busy = true
	m.errText = ""
	m.status = label + "..."
	go func() {
		result := fn(ctx)
		result.Label = label
		m.actionResults <- result
		window.Invalidate()
	}()
}

func (m *model) drainActionResults() {
	for {
		select {
		case result := <-m.actionResults:
			if result.Live {
				m.liveReloadInFlight = false
			} else {
				m.busy = false
			}
			if result.Err != nil {
				if result.Live {
					continue
				}
				if result.Label == "deleting document" && errors.Is(result.Err, ErrDialogUnavailable) {
					m.errText = ""
					m.openDeleteConfirm()
					continue
				}
				if fallback, ok := fallbackCommandForAction(result.Label); ok && dialogCanUseCommandFallback(result.Err) {
					m.errText = ""
					m.openCommandFallback(fallback, dialogFallbackText(result.Label))
					continue
				}
				text := actionErrorText(result.Err)
				if softActionError(result.Err) {
					m.errText = ""
					m.status = text
					continue
				}
				m.errText = text
				continue
			}
			m.errText = ""
			if result.DataDir != "" {
				m.cfg.DataDir = result.DataDir
				m.controller.cfg.DataDir = result.DataDir
			}
			if result.Snapshot != nil {
				if text := m.notificationForSnapshotChange(*result.Snapshot); text != "" {
					m.showToast(text)
					if result.Live {
						m.status = text
					}
				}
				m.snapshot = *result.Snapshot
				m.ensureTagClickables()
				m.ensureDocumentClickables()
				m.ensureTrashClickables()
				m.ensureSelection()
				if m.hasLiveWork() {
					m.requestLiveRefreshSoon()
				}
			}
			if result.Health != nil {
				m.snapshot.Health = *result.Health
				m.activeNav = navStatus
			}
			if result.Message != "" {
				m.status = result.Message
				if shouldToastAction(result.Label) {
					m.showToast(result.Message)
				}
			}
			if result.Close {
				m.closeRequested = true
			}
		default:
			return
		}
	}
}

func shouldToastAction(label string) bool {
	switch label {
	case "importing documents",
		"importing dropped files",
		"queueing OCR",
		"creating backup",
		"restoring backup",
		"restoring document",
		"moving data directory",
		"deleting document",
		"tagging document",
		"removing tag",
		"running doctor":
		return true
	default:
		return false
	}
}

func dialogFallbackText(label string) string {
	switch label {
	case "importing documents":
		return "native dialog unavailable; enter import path and press Enter"
	case "exporting document":
		return "native export unavailable; enter export folder and press Enter"
	case "tagging document":
		return "native dialog unavailable; enter tag name and press Enter"
	case "restoring backup":
		return "enter restore <backup.tar.gz> <target-folder> and press Enter"
	case "moving data directory":
		return "enter move-data <new-data-folder> and press Enter"
	default:
		return actionErrorText(ErrDialogUnavailable)
	}
}

func dialogCanUseCommandFallback(err error) bool {
	return errors.Is(err, ErrDialogUnavailable)
}

func fallbackCommandForAction(label string) (string, bool) {
	switch label {
	case "importing documents":
		return "import ", true
	case "exporting document":
		return "export ", true
	case "tagging document":
		return "tag ", true
	case "restoring backup":
		return "restore ", true
	case "moving data directory":
		return "move-data ", true
	default:
		return "", false
	}
}

func (m *model) openCommandFallback(command, status string) {
	m.commandOpen = true
	m.commandHelp = true
	m.command.SetText(command)
	m.focusCmd = true
	m.status = status
}

func softActionError(err error) bool {
	return errors.Is(err, ErrDialogCanceled) || errors.Is(err, ErrNoSelection) || errors.Is(err, ErrDialogUnavailable)
}

func actionErrorText(err error) string {
	switch {
	case errors.Is(err, ErrDialogCanceled):
		return "dialog canceled"
	case errors.Is(err, ErrDialogUnavailable):
		return "native dialog unavailable; use command paths such as : import <path>, : export <dir>, or : restore <backup> <dir>"
	case errors.Is(err, ErrNoSelection):
		return "no document selected"
	case errors.Is(err, backup.ErrRestoreDestinationNotEmpty):
		return "restore target is not empty; choose a new folder"
	default:
		return err.Error()
	}
}

func (m *model) zoomBy(factor float32) {
	if factor <= 0 {
		return
	}
	m.setZoomPreference(m.boardZoomValue() * factor)
}

func (m *model) centerBoard() {
	nodes := m.lastNodes
	if len(nodes) == 0 {
		nodes = layoutCanvasNodesFor(m.visibleDocuments(), m.snapshot.Graph, m.selected, m.board.Layout)
	}
	if len(nodes) == 0 || m.canvasRect.Empty() {
		m.status = "nothing to center"
		return
	}
	minX, minY := nodes[0].Rect.Min.X, nodes[0].Rect.Min.Y
	maxX, maxY := nodes[0].Rect.Max.X, nodes[0].Rect.Max.Y
	for _, node := range nodes[1:] {
		if node.Rect.Min.X < minX {
			minX = node.Rect.Min.X
		}
		if node.Rect.Min.Y < minY {
			minY = node.Rect.Min.Y
		}
		if node.Rect.Max.X > maxX {
			maxX = node.Rect.Max.X
		}
		if node.Rect.Max.Y > maxY {
			maxY = node.Rect.Max.Y
		}
	}
	centerX := float32(minX+maxX) / 2
	centerY := float32(minY+maxY) / 2
	scale := m.boardScreenScaleValue()
	m.board.ViewportX = centerX - float32(m.canvasRect.Dx())/(2*scale)
	m.board.ViewportY = centerY - float32(m.canvasRect.Dy())/(2*scale)
	m.status = "board centered"
}

func (m *model) nodePosition(documentID int64) (float64, float64, bool) {
	for _, node := range m.lastNodes {
		if node.Card.Document.ID == documentID {
			return float64(node.Rect.Min.X), float64(node.Rect.Min.Y), true
		}
	}
	return 0, 0, false
}

func (m *model) cardByID(documentID int64) (DocumentCard, bool) {
	for _, card := range m.snapshot.Documents {
		if card.Document.ID == documentID {
			return card, true
		}
	}
	return DocumentCard{}, false
}

func (m *model) trashCardByID(documentID int64) (DocumentCard, bool) {
	for _, card := range m.snapshot.Trash {
		if card.Document.ID == documentID {
			return card, true
		}
	}
	return DocumentCard{}, false
}

func (m *model) layout(gtx layout.Context) layout.Dimensions {
	fillRect(gtx, image.Rectangle{Max: gtx.Constraints.Max}, palette.appBg)
	m.addFileDropTarget(gtx, image.Rectangle{Max: gtx.Constraints.Max})

	var dims layout.Dimensions
	if m.cfg.ClientChrome {
		dims = layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(m.layoutClientChrome),
			layout.Flexed(1, m.layoutAppBody),
		)
	} else {
		dims = m.layoutAppBody(gtx)
	}
	m.layoutDropFeedback(gtx)
	if m.commandOpen {
		m.layoutCommandOverlay(gtx)
	}
	if m.restore.Open {
		m.layoutRestoreDialogOverlay(gtx)
	}
	if m.moveDialog.Open {
		m.layoutMoveDataDialogOverlay(gtx)
	}
	if m.confirm.DeleteOpen || m.confirm.PermanentDeleteOpen || m.confirm.BackupDeleteOpen || m.confirm.MoveDataOpen {
		m.layoutDeleteConfirmOverlay(gtx)
	}
	if m.tagDialog.Open {
		m.layoutTagDialogOverlay(gtx)
	}
	m.layoutToast(gtx)
	return dims
}

func (m *model) beginDropFeedback(now time.Time, mimeType string) {
	if !m.dropFeedback.Active || m.dropFeedback.Started.IsZero() {
		m.dropFeedback.Started = now
	}
	m.dropFeedback.Active = true
	m.dropFeedback.MIME = mimeType
	m.dropFeedback.Until = time.Time{}
}

func (m *model) endDropFeedback(now time.Time) {
	if !m.dropFeedback.Active && m.dropFeedback.Until.IsZero() {
		return
	}
	m.dropFeedback.Active = false
	m.dropFeedback.Until = now.Add(220 * time.Millisecond)
}

func (m *model) layoutDropFeedback(gtx layout.Context) {
	now := gtx.Now
	if m.dropFeedback.Active && !m.dropFeedback.Started.IsZero() && now.Sub(m.dropFeedback.Started) > 30*time.Second {
		m.endDropFeedback(now)
	}
	active := m.dropFeedback.Active
	if !active && (m.dropFeedback.Until.IsZero() || !now.Before(m.dropFeedback.Until)) {
		return
	}

	alpha := float32(1)
	if active {
		elapsed := now.Sub(m.dropFeedback.Started)
		alpha = float32(math.Min(1, float64(elapsed)/(140*float64(time.Millisecond))))
	} else {
		remaining := m.dropFeedback.Until.Sub(now)
		alpha = float32(math.Max(0, float64(remaining)/(220*float64(time.Millisecond))))
	}
	if alpha <= 0 {
		return
	}

	root := image.Rectangle{Max: gtx.Constraints.Max}
	if root.Dx() <= 0 || root.Dy() <= 0 {
		return
	}

	pulse := 0.5 + 0.5*math.Sin(float64(now.Sub(m.dropFeedback.Started))/(520*float64(time.Millisecond))*2*math.Pi)
	fillRect(gtx, root, colorWithAlpha(palette.accentSoft, uint8(32*alpha)))

	baseInset := m.ui(18)
	if root.Dx() < m.ui(520) {
		baseInset = m.ui(10)
	}
	for i := 0; i < 3; i++ {
		step := m.ui(10 + i*11)
		inset := baseInset + step + int(pulse*float64(m.ui(8)))
		rect := insetRect(root, inset)
		if rect.Dx() <= m.ui(80) || rect.Dy() <= m.ui(80) {
			continue
		}
		a := alpha * float32(0.62-float64(i)*0.15)
		strokeRRect(gtx, rect, m.ui(18+i*4), 2, colorWithAlpha(palette.accent, uint8(150*a)))
	}

	border := insetRect(root, baseInset)
	if border.Dx() > 0 && border.Dy() > 0 {
		strokeRRect(gtx, border, m.ui(18), 2+int(pulse*2), colorWithAlpha(palette.borderStrong, uint8(210*alpha)))
	}

	panelW := m.ui(330)
	if maxW := root.Dx() - m.ui(64); panelW > maxW {
		panelW = maxW
	}
	if panelW < m.ui(190) {
		panelW = m.ui(190)
	}
	panelH := m.ui(58)
	panel := image.Rect(0, 0, panelW, panelH)
	panel = panel.Add(image.Pt((root.Dx()-panelW)/2, m.ui(30)))
	shadow := panel.Add(image.Pt(0, m.ui(5)))
	fillRRect(gtx, shadow, m.ui(14), colorWithAlpha(palette.shadow, uint8(54*alpha)))
	fillRRect(gtx, panel, m.ui(14), colorWithAlpha(palette.panel, uint8(245*alpha)))
	strokeRRect(gtx, panel, m.ui(14), 1, colorWithAlpha(palette.borderStrong, uint8(210*alpha)))
	centerLabelAt(gtx, m.theme, image.Rect(panel.Min.X, panel.Min.Y+m.ui(7), panel.Max.X, panel.Min.Y+m.ui(31)), "Release to import", unit.Sp(15), colorWithAlpha(palette.text, uint8(255*alpha)))
	centerLabelAt(gtx, m.theme, image.Rect(panel.Min.X, panel.Min.Y+m.ui(32), panel.Max.X, panel.Min.Y+m.ui(51)), shortDropMime(m.dropFeedback.MIME), unit.Sp(11), colorWithAlpha(palette.muted, uint8(230*alpha)))

	gtx.Execute(op.InvalidateCmd{At: now.Add(16 * time.Millisecond)})
}

func shortDropMime(mimeType string) string {
	switch strings.ToLower(strings.TrimSpace(mimeType)) {
	case "text/uri-list", "x-special/gnome-copied-files", "file":
		return "Files will be added to the board"
	case "text/plain", "text/plain;charset=utf-8", "text/plain;charset=utf8", "application/text", "utf8_string", "text", "string":
		return "Text paths will be imported"
	case "":
		return "Drop target ready"
	default:
		return truncate(mimeType, 42)
	}
}

func colorWithAlpha(col color.NRGBA, alpha uint8) color.NRGBA {
	col.A = alpha
	return col
}

func (m *model) layoutAppBody(gtx layout.Context) layout.Dimensions {
	fillRect(gtx, image.Rectangle{Max: gtx.Constraints.Max}, palette.appBg)
	shell := m.shellLayoutFor(gtx.Constraints.Max.X)

	children := []layout.FlexChild{
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			width := shell.SidebarWidth
			gtx.Constraints.Min.X = width
			gtx.Constraints.Max.X = width
			return m.layoutSidebar(gtx)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return m.layoutMain(gtx)
		}),
	}
	if shell.ShowInspector {
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			width := m.inspectorWidth(gtx.Constraints.Max.X)
			gtx.Constraints.Min.X = width
			gtx.Constraints.Max.X = width
			return m.layoutInspector(gtx)
		}))
	}
	dims := layout.Flex{Axis: layout.Horizontal}.Layout(gtx, children...)
	return dims
}

type shellLayout struct {
	SidebarWidth  int
	ShowInspector bool
}

func (m *model) shellLayoutFor(totalWidth int) shellLayout {
	logicalWidth := m.logicalUIWidth(totalWidth)
	sidebarWidth := m.ui(216)
	if logicalWidth < 1120 {
		sidebarWidth = m.ui(184)
	}
	return shellLayout{
		SidebarWidth:  sidebarWidth,
		ShowInspector: m.showInspector() && logicalWidth >= 1240,
	}
}

func (m *model) inspectorWidth(totalWidth int) int {
	minWidth := m.ui(318)
	maxWidth := m.ui(520)
	width := int(float32(totalWidth) * 0.26)
	if width < minWidth {
		width = minWidth
	}
	if width > maxWidth {
		width = maxWidth
	}
	if totalWidth < m.ui(1050) {
		width = minWidth
	}
	return width
}

func (m *model) layoutClientChrome(gtx layout.Context) layout.Dimensions {
	height := m.ui(42)
	size := image.Pt(gtx.Constraints.Max.X, height)
	gtx.Constraints = layout.Exact(size)
	rect := image.Rectangle{Max: size}
	fillRect(gtx, rect, palette.sidebar)
	fillRect(gtx, image.Rect(0, height-1, size.X, height), palette.borderStrong)

	if chromeDragEnabled() {
		moveWidth := size.X - m.ui(150)
		if moveWidth < 0 {
			moveWidth = 0
		}
		moveStack := clip.Rect(image.Rect(0, 0, moveWidth, height)).Push(gtx.Ops)
		system.ActionInputOp(system.ActionMove).Add(gtx.Ops)
		moveStack.Pop()
	}

	return layout.Inset{Left: unit.Dp(14), Right: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				size := image.Pt(gtx.Constraints.Max.X, m.ui(28))
				rect := image.Rectangle{Max: size}
				leftCenterLabelAt(gtx, m.theme, rect, 0, "Koru  ·  Local workspace", unit.Sp(12), palette.sidebarText)
				return layout.Dimensions{Size: size}
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.chromeButton(gtx, &m.chromeMin, "–", system.ActionMinimize)
			}),
			layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.chromeButton(gtx, &m.chromeMax, "□", system.ActionMaximize)
			}),
			layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.chromeButton(gtx, &m.chromeClose, "×", system.ActionClose)
			}),
		)
	})
}

func chromeDragEnabled() bool {
	return strings.TrimSpace(os.Getenv("KORU_ENABLE_CHROME_DRAG")) != ""
}

func (m *model) chromeButton(gtx layout.Context, click *widget.Clickable, text string, action system.Action) layout.Dimensions {
	return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		semantic.DescriptionOp(chromeActionDescription(action)).Add(gtx.Ops)
		size := image.Pt(m.ui(34), m.ui(28))
		gtx.Constraints = layout.Exact(size)
		rect := image.Rectangle{Max: size}
		bg := palette.sidebar
		fg := palette.sidebarText
		if click.Pressed() {
			bg = palette.borderStrong
		} else if click.Hovered() {
			if action == system.ActionClose {
				bg = palette.danger
				fg = palette.onAccent
			} else {
				bg = palette.sidebarAlt
			}
		}
		fillRRect(gtx, rect, 7, bg)
		if gtx.Focused(click) {
			strokeRRect(gtx, insetRect(rect, 1), 6, 2, palette.focus)
		}
		centerLabelAt(gtx, m.theme, rect, text, unit.Sp(15), fg)
		return layout.Dimensions{Size: size}
	})
}

func chromeActionDescription(action system.Action) string {
	switch action {
	case system.ActionMinimize:
		return "Minimize window"
	case system.ActionMaximize:
		return "Maximize window"
	case system.ActionClose:
		return "Close window"
	default:
		return "Window action"
	}
}

func (m *model) showInspector() bool {
	return m.activeNav == navBoard || m.activeNav == navDocs
}

func (m *model) layoutSidebar(gtx layout.Context) layout.Dimensions {
	fillRect(gtx, image.Rectangle{Max: gtx.Constraints.Max}, palette.sidebar)
	fillRect(gtx, image.Rect(gtx.Constraints.Max.X-1, 0, gtx.Constraints.Max.X, gtx.Constraints.Max.Y), palette.sidebarAlt)
	dense := m.logicalUIHeight(gtx.Constraints.Max.Y) < 600
	inset := layout.Inset{Top: unit.Dp(16), Bottom: unit.Dp(14), Left: unit.Dp(14), Right: unit.Dp(14)}
	if dense {
		inset = layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(10), Right: unit.Dp(10)}
	}

	return inset.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.layoutSidebarBrand(gtx, dense)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				sections := make([]layout.FlexChild, 0, len(navSections)*2)
				for index, section := range navSections {
					section := section
					if index > 0 {
						gap := unit.Dp(9)
						if dense {
							gap = unit.Dp(4)
						}
						sections = append(sections, layout.Rigid(layout.Spacer{Height: gap}.Layout))
					}
					sections = append(sections, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return m.layoutSidebarNavSection(gtx, section, dense)
					}))
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, sections...)
			}),
		}
		if !dense {
			children = append(children,
				layout.Rigid(layout.Spacer{Height: unit.Dp(14)}.Layout),
				layout.Rigid(m.layoutWorkspaceSummary),
			)
		}
		children = append(children,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: gtx.Constraints.Min}
			}),
			layout.Rigid(m.layoutSidebarFooter),
		)
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

func (m *model) layoutSidebarNavSection(gtx layout.Context, section navSection, dense bool) layout.Dimensions {
	children := make([]layout.FlexChild, 0, len(section.Items)*2+2)
	if !dense {
		children = append(children,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, m.theme, section.Label, unit.Sp(10), palette.sidebarMuted)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(5)}.Layout),
		)
	}
	for index, item := range section.Items {
		item := item
		if index > 0 {
			children = append(children, layout.Rigid(layout.Spacer{Height: unit.Dp(2)}.Layout))
		}
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			click := m.nav[item]
			return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				semantic.Button.Add(gtx.Ops)
				semantic.SelectedOp(item == m.activeNav).Add(gtx.Ops)
				bg := palette.sidebar
				fg := palette.sidebarMuted
				if item == m.activeNav {
					bg = palette.sidebarAlt
					fg = palette.sidebarText
				} else if click.Hovered() {
					bg = colorWithAlpha(palette.sidebarAlt, 150)
					fg = palette.sidebarText
				}
				rowHeight := 36
				fontSize := unit.Sp(13)
				if dense {
					rowHeight = 30
					fontSize = unit.Sp(12)
				}
				rect := image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, m.ui(rowHeight))}
				fillRRect(gtx, rect, 8, bg)
				if item == m.activeNav {
					fillRRect(gtx, image.Rect(0, m.ui(7), m.ui(3), m.ui(rowHeight-7)), 2, palette.accent)
				}
				border := color.NRGBA{}
				width := 0
				if gtx.Focused(click) {
					border = palette.focus
					width = 2
				}
				if width > 0 {
					strokeRRect(gtx, insetRect(rect, 1), 7, width, border)
				}
				leftCenterLabelAt(gtx, m.theme, rect, m.ui(12), string(item), fontSize, fg)
				return layout.Dimensions{Size: rect.Max}
			})
		}))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
}

func (m *model) layoutSidebarBrand(gtx layout.Context, dense bool) layout.Dimensions {
	logoSide := 48
	if dense {
		logoSide = 34
	}
	logoSize := image.Pt(m.ui(logoSide), m.ui(logoSide))
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			drawKoruLogo(gtx, image.Rectangle{Max: logoSize}, palette.accent)
			return layout.Dimensions{Size: logoSize}
		}),
		layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			if dense {
				return label(gtx, m.theme, "Koru", unit.Sp(19), palette.sidebarText)
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return label(gtx, m.theme, "Koru", unit.Sp(22), palette.sidebarText)
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return clippedLabel(gtx, m.theme, "Local document workspace", unit.Sp(10), palette.sidebarMuted, 2)
				}),
			)
		}),
	)
}

func (m *model) layoutWorkspaceSummary(gtx layout.Context) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, m.ui(84))
	gtx.Constraints = layout.Exact(size)
	rect := image.Rectangle{Max: size}
	fillRRect(gtx, rect, 10, palette.sidebarAlt)
	strokeRRect(gtx, rect, 10, 1, palette.border)
	healthText := "Local data healthy"
	healthColor := palette.success
	if findings := len(m.snapshot.Health.Issues); findings > 0 {
		healthText = fmt.Sprintf("%d findings need review", findings)
		healthColor = palette.warn
	}
	return layout.Inset{Top: unit.Dp(11), Bottom: unit.Dp(10), Left: unit.Dp(11), Right: unit.Dp(11)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clippedLabel(gtx, m.theme, fmt.Sprintf("%d documents  ·  %d tags", len(m.snapshot.Documents), len(m.snapshot.Tags)), unit.Sp(12), palette.sidebarText, 1)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(7)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clippedLabel(gtx, m.theme, healthText, unit.Sp(11), healthColor, 1)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clippedLabel(gtx, m.theme, "On-device workspace", unit.Sp(10), palette.sidebarMuted, 1)
			}),
		)
	})
}

func (m *model) layoutSidebarFooter(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return label(gtx, m.theme, "LOCAL-FIRST", unit.Sp(9), palette.sidebarMuted)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return label(gtx, m.theme, "v"+m.version, unit.Sp(10), palette.sidebarText)
		}),
	)
}

func (m *model) layoutMain(gtx layout.Context) layout.Dimensions {
	fillRect(gtx, image.Rectangle{Max: gtx.Constraints.Max}, palette.canvas)
	children := make([]layout.FlexChild, 0, 3)
	if m.showSearchToolbar() {
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.layoutToolbar(gtx)
		}))
	}
	children = append(children,
		layout.Flexed(1, m.layoutContent),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.layoutStatus(gtx)
		}),
	)
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
}

func (m *model) showSearchToolbar() bool {
	return m.activeNav == navBoard || m.activeNav == navDocs
}

func (m *model) layoutToolbar(gtx layout.Context) layout.Dimensions {
	toolbarHeight := m.ui(96)
	fillRect(gtx, image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, toolbarHeight)}, palette.canvas)
	fillRect(gtx, image.Rect(0, toolbarHeight-1, gtx.Constraints.Max.X, toolbarHeight), palette.border)
	return layout.Inset{Top: unit.Dp(15), Bottom: unit.Dp(13), Left: unit.Dp(18), Right: unit.Dp(18)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		maxWidth := gtx.Constraints.Max.X
		hasSelection := m.selected > 0
		children := make([]layout.FlexChild, 0, 16)
		if maxWidth >= m.ui(650) {
			title := "Board"
			if m.activeNav == navDocs {
				title = "Documents"
			}
			children = append(children,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					titleWidth := m.ui(158)
					gtx.Constraints.Min.X = titleWidth
					gtx.Constraints.Max.X = titleWidth
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return label(gtx, m.theme, title, unit.Sp(21), palette.text)
						}),
						layout.Rigid(layout.Spacer{Height: unit.Dp(3)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							meta := fmt.Sprintf("%d visible / %d total", len(m.visibleDocuments()), len(m.snapshot.Documents))
							return label(gtx, m.theme, meta, unit.Sp(12), palette.muted)
						}),
					)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(14)}.Layout),
			)
		}
		children = append(children,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				rect := image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, m.ui(46))}
				fillRRect(gtx, rect, 9, palette.panel)
				border := palette.border
				borderWidth := 1
				if gtx.Focused(&m.search) {
					border = palette.focus
					borderWidth = 2
				}
				strokeRRect(gtx, rect, 9, borderWidth, border)
				return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(14), Right: unit.Dp(14)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					editor := material.Editor(m.theme, &m.search, "Search names, tags, or document text  /")
					editor.TextSize = unit.Sp(15)
					editor.Color = palette.text
					editor.HintColor = palette.muted
					dims := editor.Layout(gtx)
					if m.focusSearch {
						gtx.Execute(key.FocusCmd{Tag: &m.search})
						m.focusSearch = false
					}
					return dims
				})
			}),
		)
		addDocumentButton := func(click *widget.Clickable, text string, width int) {
			children = append(children,
				layout.Rigid(layout.Spacer{Width: unit.Dp(7)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return m.toolbarButton(gtx, click, text, width, false, hasSelection)
				}),
			)
		}
		children = append(children,
			layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.toolbarButton(gtx, &m.importBtn, "Add files", 94, true, true)
			}),
		)
		if maxWidth >= m.ui(500) {
			addDocumentButton(&m.openBtn, "Open", 62)
		}
		if maxWidth >= m.ui(585) {
			addDocumentButton(&m.exportBtn, "Export", 68)
		}
		if maxWidth >= m.ui(670) {
			addDocumentButton(&m.tagBtn, "Tag", 52)
		}
		if maxWidth >= m.ui(500) {
			addDocumentButton(&m.deleteBtn, "Delete", 68)
		}
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
	})
}

func (m *model) toolbarButton(gtx layout.Context, click *widget.Clickable, text string, width int, primary bool, enabled bool) layout.Dimensions {
	layoutButton := func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		semantic.EnabledOp(enabled).Add(gtx.Ops)
		size := image.Pt(m.ui(width), m.ui(40))
		gtx.Constraints = layout.Exact(size)
		rect := image.Rectangle{Max: size}
		bg := palette.panel
		fg := palette.text
		border := palette.border
		if primary {
			bg = palette.accent
			fg = palette.onAccent
			border = palette.accent
		} else {
			bg = palette.panelAlt
		}
		if !enabled {
			bg = palette.canvas
			fg = palette.disabledText
			border = palette.disabledBorder
		} else if click.Pressed() {
			if primary {
				bg = palette.borderStrong
			} else {
				bg = palette.accentSoft
			}
			border = palette.borderStrong
		} else if click.Hovered() {
			if primary {
				bg = palette.borderStrong
			} else {
				bg = palette.cardSelected
			}
		}
		fillRRect(gtx, rect, 8, bg)
		borderWidth := 1
		if enabled && click != nil && gtx.Focused(click) {
			border = palette.focus
			borderWidth = 2
		}
		strokeRRect(gtx, insetRect(rect, borderWidth-1), 8, borderWidth, border)
		centerLabelAt(gtx, m.theme, rect, text, unit.Sp(14), fg)
		return layout.Dimensions{Size: size}
	}
	if click == nil || !enabled {
		return layoutButton(gtx)
	}
	return click.Layout(gtx, layoutButton)
}

func (m *model) dangerButton(gtx layout.Context, click *widget.Clickable, text string, width int, enabled bool) layout.Dimensions {
	layoutButton := func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		semantic.EnabledOp(enabled).Add(gtx.Ops)
		size := image.Pt(m.ui(width), m.ui(40))
		gtx.Constraints = layout.Exact(size)
		rect := image.Rectangle{Max: size}
		bg := palette.panel
		fg := palette.danger
		border := palette.dangerSoft
		if !enabled {
			bg = palette.canvas
			fg = palette.disabledText
			border = palette.disabledBorder
		} else if click != nil && click.Pressed() {
			bg = palette.danger
			fg = palette.onAccent
			border = palette.danger
		} else if click != nil && click.Hovered() {
			bg = palette.dangerSoft
			border = palette.danger
		}
		fillRRect(gtx, rect, 8, bg)
		borderWidth := 1
		if enabled && click != nil && gtx.Focused(click) {
			border = palette.focus
			borderWidth = 2
		}
		strokeRRect(gtx, insetRect(rect, borderWidth-1), 8, borderWidth, border)
		centerLabelAt(gtx, m.theme, rect, text, unit.Sp(14), fg)
		return layout.Dimensions{Size: size}
	}
	if click == nil || !enabled {
		return layoutButton(gtx)
	}
	return click.Layout(gtx, layoutButton)
}

func (m *model) layoutBoard(gtx layout.Context) layout.Dimensions {
	rect := image.Rectangle{Max: gtx.Constraints.Max}
	m.canvasRect = rect
	m.boardControlRect = m.boardControlsRect(rect)
	fillRect(gtx, rect, palette.canvas)
	m.drawDotGrid(gtx, rect)
	m.addBoardInput(gtx, rect, m.boardControlRect)

	visible := m.visibleDocuments()
	if len(visible) == 0 {
		m.lastNodes = nil
		m.layoutBoardEmptyState(gtx, rect)
		return layout.Dimensions{Size: rect.Max}
	}

	nodes := layoutCanvasNodesFor(visible, m.snapshot.Graph, m.selected, m.board.Layout)
	m.lastNodes = nodes
	if m.centerOnFirstBoard {
		m.centerOnFirstBoard = false
		m.centerBoard()
	}
	visibleSet := visibleDocumentSet(visible)
	centers := nodeCenters(nodes)
	boardClip := clip.Rect(rect).Push(gtx.Ops)
	for _, edge := range visibleGraphEdges(m.snapshot.Graph, visibleSet, m.selected, m.board.ShowAllEdges) {
		from, okFrom := centers[edge.FromDocumentID]
		to, okTo := centers[edge.ToDocumentID]
		if !okFrom || !okTo {
			continue
		}
		lineWidth := 2 * m.boardScreenScaleValue()
		if lineWidth < 1 {
			lineWidth = 1
		}
		drawStyledLine(gtx, m.boardToScreen(from), m.boardToScreen(to), lineWidth, edgeColor(edge.Kind), edgePatternFor(edge.Kind))
	}

	for _, node := range nodes {
		m.drawCard(gtx, node)
	}
	boardClip.Pop()
	m.layoutBoardControls(gtx, rect)

	return layout.Dimensions{Size: rect.Max}
}

func (m *model) layoutBoardEmptyState(gtx layout.Context, root image.Rectangle) layout.Dimensions {
	panel := centeredRect(root, image.Pt(m.ui(560), m.ui(304)), m.ui(24))
	if panel.Empty() {
		return layout.Dimensions{Size: root.Size()}
	}
	defer op.Offset(panel.Min).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(panel.Size())
	local := image.Rectangle{Max: panel.Size()}
	shadow := local.Add(image.Pt(0, m.ui(7)))
	fillRRect(gtx, shadow, m.ui(18), palette.shadow)
	fillRRect(gtx, local, m.ui(18), palette.panel)
	strokeRRect(gtx, local, m.ui(18), 1, palette.border)

	hasDocuments := len(m.snapshot.Documents) > 0
	title := "Build your local document workspace"
	description := "Drop files anywhere in Koru or choose files from your computer. Originals stay on this device."
	cta := "Add your first files"
	click := &m.onboardingImport
	footnote := "PDF · images · office files · text"
	if hasDocuments {
		title = "Nothing matches this view"
		description = "Your documents are still here. Clear the active search or tag filter to return to the full board."
		cta = "Clear filters"
		click = &m.emptyClear
		footnote = fmt.Sprintf("%d documents in this workspace", len(m.snapshot.Documents))
	}

	layout.Inset{Top: unit.Dp(25), Bottom: unit.Dp(22), Left: unit.Dp(30), Right: unit.Dp(30)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				size := image.Pt(m.ui(54), m.ui(54))
				drawKoruLogo(gtx, image.Rectangle{Max: size}, palette.accent)
				return layout.Dimensions{Size: size}
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(15)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clippedLabel(gtx, m.theme, title, unit.Sp(21), palette.text, 1)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.X = m.ui(450)
				return clippedLabel(gtx, m.theme, description, unit.Sp(13), palette.muted, 2)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(18)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				width := 154
				if !hasDocuments {
					width = 164
				}
				return m.toolbarButton(gtx, click, cta, width, true, true)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clippedLabel(gtx, m.theme, footnote, unit.Sp(11), palette.muted, 1)
			}),
		)
	})
	return layout.Dimensions{Size: root.Size()}
}

func centeredRect(root image.Rectangle, preferred image.Point, margin int) image.Rectangle {
	if root.Empty() || preferred.X <= 0 || preferred.Y <= 0 {
		return image.Rectangle{}
	}
	maxWidth := root.Dx() - 2*margin
	maxHeight := root.Dy() - 2*margin
	if maxWidth <= 0 || maxHeight <= 0 {
		return image.Rectangle{}
	}
	if preferred.X > maxWidth {
		preferred.X = maxWidth
	}
	if preferred.Y > maxHeight {
		preferred.Y = maxHeight
	}
	x := root.Min.X + (root.Dx()-preferred.X)/2
	y := root.Min.Y + (root.Dy()-preferred.Y)/2
	return image.Rect(x, y, x+preferred.X, y+preferred.Y)
}

func (m *model) layoutBoardControls(gtx layout.Context, rect image.Rectangle) {
	if rect.Empty() {
		return
	}
	panel := m.boardControlsRect(rect)

	defer op.Offset(panel.Min).Push(gtx.Ops).Pop()
	size := panel.Size()
	gtx.Constraints = layout.Exact(size)
	shadow := image.Rect(m.ui(2), m.ui(3), size.X+m.ui(2), size.Y+m.ui(3))
	fillRRect(gtx, shadow, 12, palette.shadow)
	fillRRect(gtx, image.Rectangle{Max: size}, 12, palette.panel)
	strokeRRect(gtx, image.Rectangle{Max: size}, 12, 1, palette.border)

	returnInset := layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(10), Right: unit.Dp(10)}
	returnInset.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.toolbarButton(gtx, &m.zoomOutBtn, "-", 42, false, true)
			}),
			layout.Rigid(layout.Spacer{Width: unit.Dp(7)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.floatingValuePill(gtx, fmt.Sprintf("%.0f%%", m.boardZoomValue()*100), 62)
			}),
			layout.Rigid(layout.Spacer{Width: unit.Dp(7)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.toolbarButton(gtx, &m.zoomInBtn, "+", 42, false, true)
			}),
			layout.Rigid(layout.Spacer{Width: unit.Dp(7)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.toolbarButton(gtx, &m.centerBtn, "Center", 76, false, true)
			}),
		)
	})
}

func (m *model) boardControlsRect(rect image.Rectangle) image.Rectangle {
	if rect.Empty() {
		return image.Rectangle{}
	}
	panelW := m.ui(258)
	panelH := m.ui(56)
	margin := m.ui(22)
	x := rect.Max.X - panelW - margin
	y := rect.Max.Y - panelH - margin
	if x < rect.Min.X+margin {
		x = rect.Min.X + margin
	}
	if y < rect.Min.Y+margin {
		y = rect.Min.Y + margin
	}
	return image.Rect(x, y, x+panelW, y+panelH)
}

func (m *model) floatingValuePill(gtx layout.Context, text string, width int) layout.Dimensions {
	size := image.Pt(m.ui(width), m.ui(40))
	gtx.Constraints = layout.Exact(size)
	rect := image.Rectangle{Max: size}
	fillRRect(gtx, rect, 8, palette.accentSoft)
	strokeRRect(gtx, rect, 8, 1, palette.borderStrong)
	centerLabelAt(gtx, m.theme, rect, text, unit.Sp(13), palette.text)
	return layout.Dimensions{Size: size}
}

func (m *model) addBoardInput(gtx layout.Context, rect, exclude image.Rectangle) {
	for _, area := range boardInputAreas(rect, exclude) {
		m.addBoardInputArea(gtx, area)
	}
}

func (m *model) addBoardInputArea(gtx layout.Context, rect image.Rectangle) {
	if rect.Empty() {
		return
	}
	stack := clip.Rect(rect).Push(gtx.Ops)
	event.Op(gtx.Ops, &m.boardTag)
	if m.board.Drag.Active {
		pointer.CursorGrabbing.Add(gtx.Ops)
	} else {
		pointer.CursorGrab.Add(gtx.Ops)
	}
	stack.Pop()
}

func boardInputAreas(rect, exclude image.Rectangle) []image.Rectangle {
	if rect.Empty() {
		return nil
	}
	exclude = exclude.Intersect(rect)
	if exclude.Empty() {
		return []image.Rectangle{rect}
	}
	areas := make([]image.Rectangle, 0, 4)
	add := func(area image.Rectangle) {
		if !area.Empty() {
			areas = append(areas, area)
		}
	}
	add(image.Rect(rect.Min.X, rect.Min.Y, rect.Max.X, exclude.Min.Y))
	add(image.Rect(rect.Min.X, exclude.Max.Y, rect.Max.X, rect.Max.Y))
	add(image.Rect(rect.Min.X, exclude.Min.Y, exclude.Min.X, exclude.Max.Y))
	add(image.Rect(exclude.Max.X, exclude.Min.Y, rect.Max.X, exclude.Max.Y))
	return areas
}

func (m *model) layoutContent(gtx layout.Context) layout.Dimensions {
	switch m.activeNav {
	case navDocs:
		return m.layoutDocumentList(gtx)
	case navTrash:
		return m.layoutTrash(gtx)
	case navStatus:
		return m.layoutStatusHub(gtx)
	case navBackups:
		return m.layoutBackupRestore(gtx)
	case navSettings:
		return m.layoutSettings(gtx)
	case navAbout:
		return m.layoutAbout(gtx)
	default:
		return m.layoutBoard(gtx)
	}
}

func (m *model) layoutAbout(gtx layout.Context) layout.Dimensions {
	root := image.Rectangle{Max: gtx.Constraints.Max}
	fillRect(gtx, root, palette.canvas)

	return layout.Inset{Top: unit.Dp(34), Bottom: unit.Dp(28), Left: unit.Dp(36), Right: unit.Dp(36)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		width := gtx.Constraints.Max.X
		if maxWidth := m.ui(860); width > maxWidth {
			width = maxWidth
		}
		gtx.Constraints.Max.X = width
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						size := image.Pt(m.ui(76), m.ui(76))
						drawKoruLogo(gtx, image.Rectangle{Max: size}, palette.accent)
						return layout.Dimensions{Size: size}
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(18)}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return label(gtx, m.theme, "Koru", unit.Sp(28), palette.text)
							}),
							layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return label(gtx, m.theme, "Desktop-first · local-first document workspace", unit.Sp(14), palette.muted)
							}),
						)
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(28)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.aboutPanel(gtx)
			}),
		)
	})
}

func (m *model) aboutPanel(gtx layout.Context) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, m.ui(360))
	gtx.Constraints = layout.Exact(size)
	rect := image.Rectangle{Max: size}
	fillRRect(gtx, rect, 10, palette.panel)
	strokeRRect(gtx, rect, 10, 1, palette.border)

	layout.UniformInset(unit.Dp(22)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, m.theme, "Koru Desktop", unit.Sp(20), palette.text)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clippedLabel(gtx, m.theme, "A private desktop workspace for collecting, searching, arranging, and recovering personal documents without sending originals to a cloud service.", unit.Sp(14), palette.muted, 3)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(24)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.aboutFactRow(gtx, "Version", "v"+m.version)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.aboutFactRow(gtx, "Storage", "Local, on this device")
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.aboutFactRow(gtx, "Source", "github.com/Tunahanyrd/koru")
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.aboutFactRow(gtx, "Logo", "Vector artwork by @btdrws")
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(24)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return m.aboutLinkButton(gtx, &m.aboutGitHub, "View repository", 140)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return m.aboutLinkButton(gtx, &m.aboutLinkedIn, "Developer profile", 144)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return m.aboutLinkButton(gtx, &m.aboutInstagram, "Logo artist", 118)
					}),
				)
			}),
		)
	})
	return layout.Dimensions{Size: size}
}

func (m *model) aboutFactRow(gtx layout.Context, key, value string) layout.Dimensions {
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			width := m.ui(112)
			gtx.Constraints.Min.X = width
			gtx.Constraints.Max.X = width
			return label(gtx, m.theme, key, unit.Sp(13), palette.muted)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return clippedLabel(gtx, m.theme, value, unit.Sp(14), palette.text, 1)
		}),
	)
}

func (m *model) aboutLinkButton(gtx layout.Context, click *widget.Clickable, text string, width int) layout.Dimensions {
	return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		size := image.Pt(m.ui(width), m.ui(42))
		gtx.Constraints = layout.Exact(size)
		rect := image.Rectangle{Max: size}
		bg := palette.panelAlt
		border := palette.border
		if click.Pressed() {
			bg = palette.accentSoft
			border = palette.borderStrong
		} else if click.Hovered() {
			bg = palette.cardSelected
		}
		fillRRect(gtx, rect, 8, bg)
		borderWidth := 1
		if gtx.Focused(click) {
			border = palette.focus
			borderWidth = 2
		}
		strokeRRect(gtx, insetRect(rect, borderWidth-1), 8, borderWidth, border)
		centerLabelAt(gtx, m.theme, rect, text, unit.Sp(14), palette.text)
		return layout.Dimensions{Size: size}
	})
}

func (m *model) layoutDocumentList(gtx layout.Context) layout.Dimensions {
	return m.layoutDocumentTable(gtx, m.visibleDocuments())
}

func (m *model) layoutTrash(gtx layout.Context) layout.Dimensions {
	m.ensureTrashClickables()
	fillRect(gtx, image.Rectangle{Max: gtx.Constraints.Max}, palette.canvas)
	return layout.UniformInset(unit.Dp(22)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		count := len(m.snapshot.Trash)
		itemCount := count + 2
		if count == 0 {
			itemCount = 3
		}
		return m.trashList.Layout(gtx, itemCount, func(gtx layout.Context, index int) layout.Dimensions {
			switch index {
			case 0:
				return layout.Inset{Bottom: unit.Dp(16)}.Layout(gtx, m.trashHeader)
			case 1:
				return layout.Inset{Bottom: unit.Dp(7)}.Layout(gtx, m.trashTableHeader)
			case 2:
				if count == 0 {
					return m.emptyContentPanel(gtx, "Trash is empty", "Soft-deleted documents will stay recoverable here until you remove them permanently.", 132)
				}
			}
			card := m.snapshot.Trash[index-2]
			return layout.Inset{Bottom: unit.Dp(7)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return m.trashTableRow(gtx, card)
			})
		})
	})
}

func (m *model) trashHeader(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return label(gtx, m.theme, "Trash", unit.Sp(22), palette.text)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return label(gtx, m.theme, fmt.Sprintf("%d soft-deleted documents", len(m.snapshot.Trash)), unit.Sp(12), palette.muted)
		}),
	)
}

func (m *model) trashTableHeader(gtx layout.Context) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, m.ui(34))
	gtx.Constraints = layout.Exact(size)
	rect := image.Rectangle{Max: size}
	fillRRect(gtx, rect, 8, palette.panelAlt)
	strokeRRect(gtx, rect, 8, 1, palette.border)
	return layout.Inset{Top: unit.Dp(9), Left: unit.Dp(12), Right: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return m.trashTableColumns(gtx, trashTableValues{
					ID:      "ID",
					Name:    "Name",
					Type:    "Type",
					Deleted: "Deleted",
					Size:    "Size",
					Tags:    "Tags",
				}, palette.muted, true)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = m.ui(94)
				gtx.Constraints.Max.X = m.ui(174)
				return layout.Dimensions{Size: gtx.Constraints.Min}
			}),
		)
	})
}

type trashTableValues struct {
	ID      string
	Name    string
	Type    string
	Deleted string
	Size    string
	Tags    string
}

func (m *model) trashTableRow(gtx layout.Context, card DocumentCard) layout.Dimensions {
	rowHeight := m.ui(68)
	size := image.Pt(gtx.Constraints.Max.X, rowHeight)
	gtx.Constraints = layout.Exact(size)
	rect := image.Rectangle{Max: size}
	click := m.trashRows[card.Document.ID]
	if click == nil {
		click = new(widget.Clickable)
		m.trashRows[card.Document.ID] = click
	}
	border := palette.border
	borderWidth := 1
	if gtx.Focused(click) {
		border = palette.focus
		borderWidth = 2
	}
	fillRRect(gtx, rect, 9, palette.panel)
	strokeRRect(gtx, insetRect(rect, borderWidth-1), 9, borderWidth, border)

	deleted := "-"
	if card.Document.DeletedAt != nil {
		deleted = card.Document.DeletedAt.Local().Format("2006-01-02 15:04")
	}
	tags := "-"
	if len(card.Tags) > 0 {
		tags = strings.Join(card.Tags, ", ")
	}
	values := trashTableValues{
		ID:      fmt.Sprintf("#%d", card.Document.ID),
		Name:    card.Document.DisplayName,
		Type:    fileKindLabel(card.Document),
		Deleted: deleted,
		Size:    humanSize(card.StoredObject.StoredSize),
		Tags:    tags,
	}

	return layout.Inset{Top: unit.Dp(10), Bottom: unit.Dp(9), Left: unit.Dp(12), Right: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					semantic.Button.Add(gtx.Ops)
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return m.trashTableColumns(gtx, values, palette.text, false)
				})
			}),
			layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.toolbarButton(gtx, m.trashRestore[card.Document.ID], "Restore", 84, false, true)
			}),
			layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.dangerButton(gtx, m.trashDelete[card.Document.ID], "Delete", 76, true)
			}),
		)
	})
}

func (m *model) trashTableColumns(gtx layout.Context, values trashTableValues, col color.NRGBA, header bool) layout.Dimensions {
	size := unit.Sp(12)
	if header {
		size = unit.Sp(11)
	}
	tiny := gtx.Constraints.Max.X < m.ui(760)
	children := []layout.FlexChild{
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.documentCell(gtx, values.ID, 54, size, col)
		}),
		layout.Flexed(1.8, func(gtx layout.Context) layout.Dimensions {
			return m.documentCellFlex(gtx, values.Name, size, col)
		}),
	}
	if !tiny {
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.documentCell(gtx, values.Type, 76, size, col)
		}))
	}
	children = append(children,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.documentCell(gtx, values.Deleted, 132, size, palette.muted)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.documentCell(gtx, values.Size, 86, size, col)
		}),
	)
	if !tiny {
		children = append(children, layout.Flexed(1.2, func(gtx layout.Context) layout.Dimensions {
			return m.documentCellFlex(gtx, values.Tags, size, col)
		}))
	}
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
}

func (m *model) layoutDocumentTable(gtx layout.Context, cards []DocumentCard) layout.Dimensions {
	m.ensureDocumentClickables()
	fillRect(gtx, image.Rectangle{Max: gtx.Constraints.Max}, palette.canvas)
	return layout.UniformInset(unit.Dp(22)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.documentTableHeader(gtx)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(7)}.Layout),
		}
		if len(cards) == 0 {
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				title := "No documents yet"
				caption := "Use Add files or drop files anywhere in Koru to start your local library."
				if len(m.snapshot.Documents) > 0 {
					title = "No matching documents"
					caption = "Adjust the search or active tag filter to see the rest of your library."
				}
				return m.emptyContentPanel(gtx, title, caption, 132)
			}))
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
		}
		for _, card := range cards {
			card := card
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.documentTableRow(gtx, card)
			}))
			children = append(children, layout.Rigid(layout.Spacer{Height: unit.Dp(7)}.Layout))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

func (m *model) documentTableHeader(gtx layout.Context) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, m.ui(34))
	gtx.Constraints = layout.Exact(size)
	rect := image.Rectangle{Max: size}
	fillRRect(gtx, rect, 8, palette.panelAlt)
	strokeRRect(gtx, rect, 8, 1, palette.border)
	return layout.Inset{Top: unit.Dp(9), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return m.documentTableColumns(gtx, documentTableValues{
			ID:       "ID",
			Name:     "Name",
			Type:     "Type",
			Status:   "Status",
			Size:     "Size",
			Tags:     "Tags",
			OCR:      "OCR",
			Imported: "Imported",
		}, palette.muted, true)
	})
}

type documentTableValues struct {
	ID       string
	Name     string
	Type     string
	Status   string
	Size     string
	Tags     string
	OCR      string
	Imported string
}

func (m *model) documentTableRow(gtx layout.Context, card DocumentCard) layout.Dimensions {
	rowHeight := m.ui(64)
	actionWidth := m.ui(154)
	size := image.Pt(gtx.Constraints.Max.X, rowHeight)
	gtx.Constraints = layout.Exact(size)
	rect := image.Rectangle{Max: size}
	click := m.docRows[card.Document.ID]
	if click == nil {
		click = new(widget.Clickable)
		m.docRows[card.Document.ID] = click
	}
	bg := palette.panel
	border := palette.border
	borderWidth := 1
	if card.Document.ID == m.selected {
		bg = palette.cardSelected
		border = palette.borderStrong
	}
	if gtx.Focused(click) {
		border = palette.focus
		borderWidth = 2
	}
	fillRRect(gtx, rect, 9, bg)
	strokeRRect(gtx, insetRect(rect, borderWidth-1), 9, borderWidth, border)

	values := documentTableValues{
		ID:       fmt.Sprintf("#%d", card.Document.ID),
		Name:     card.Document.DisplayName,
		Type:     fileKindLabel(card.Document),
		Status:   string(card.Document.Status),
		Size:     humanSize(card.StoredObject.StoredSize),
		Tags:     "-",
		OCR:      "none",
		Imported: card.Document.ImportedAt.Local().Format("2006-01-02 15:04"),
	}
	if len(card.Tags) > 0 {
		values.Tags = strings.Join(card.Tags, ", ")
	}
	if card.OCRPreview != "" {
		values.OCR = truncate(card.OCRPreview, 48)
	} else if card.SearchPreview != "" {
		values.OCR = truncate(card.SearchPreview, 48)
	}

	return layout.Inset{Top: unit.Dp(9), Bottom: unit.Dp(8), Left: unit.Dp(12), Right: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					semantic.Button.Add(gtx.Ops)
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return m.documentTableColumns(gtx, values, palette.text, false)
				})
			}),
			layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.X = actionWidth
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return m.toolbarButton(gtx, m.docTagBtns[card.Document.ID], "Tag", 54, false, true)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						enabled := documentOCRable(card.Document)
						return m.toolbarButton(gtx, m.docOCRBtns[card.Document.ID], "Re-OCR", 78, false, enabled)
					}),
				)
			}),
		)
	})
}

func (m *model) documentTableColumns(gtx layout.Context, values documentTableValues, col color.NRGBA, header bool) layout.Dimensions {
	size := unit.Sp(12)
	if header {
		size = unit.Sp(11)
	}
	compact := gtx.Constraints.Max.X < m.ui(980)
	tiny := gtx.Constraints.Max.X < m.ui(760)
	children := []layout.FlexChild{
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.documentCell(gtx, values.ID, 54, size, col)
		}),
		layout.Flexed(1.8, func(gtx layout.Context) layout.Dimensions {
			return m.documentCellFlex(gtx, values.Name, size, col)
		}),
	}
	if !tiny {
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.documentCell(gtx, values.Type, 72, size, col)
		}))
	}
	children = append(children,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.documentCell(gtx, values.Status, 92, size, col)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.documentCell(gtx, values.Size, 86, size, col)
		}),
	)
	if !tiny {
		children = append(children, layout.Flexed(1.2, func(gtx layout.Context) layout.Dimensions {
			return m.documentCellFlex(gtx, values.Tags, size, col)
		}))
	}
	if !compact {
		children = append(children,
			layout.Flexed(1.4, func(gtx layout.Context) layout.Dimensions {
				return m.documentCellFlex(gtx, values.OCR, size, palette.muted)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.documentCell(gtx, values.Imported, 124, size, palette.muted)
			}),
		)
	}
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
}

func (m *model) documentCell(gtx layout.Context, text string, width int, size unit.Sp, col color.NRGBA) layout.Dimensions {
	gtx.Constraints.Min.X = m.ui(width)
	gtx.Constraints.Max.X = m.ui(width)
	return clippedLabel(gtx, m.theme, text, size, col, 1)
}

func (m *model) documentCellFlex(gtx layout.Context, text string, size unit.Sp, col color.NRGBA) layout.Dimensions {
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return clippedLabel(gtx, m.theme, text, size, col, 1)
}

func (m *model) emptyTablePanel(gtx layout.Context, text string) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, m.ui(84))
	gtx.Constraints = layout.Exact(size)
	rect := image.Rectangle{Max: size}
	fillRRect(gtx, rect, 9, palette.panel)
	strokeRRect(gtx, rect, 9, 1, palette.border)
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return label(gtx, m.theme, text, unit.Sp(13), palette.muted)
	})
}

func (m *model) emptyContentPanel(gtx layout.Context, title, caption string, height int) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, m.ui(height))
	gtx.Constraints = layout.Exact(size)
	rect := image.Rectangle{Max: size}
	fillRRect(gtx, rect, 12, palette.panel)
	strokeRRect(gtx, rect, 12, 1, palette.border)
	fillRRect(gtx, image.Rect(m.ui(18), m.ui(20), m.ui(22), size.Y-m.ui(20)), 2, palette.accent)
	return layout.Inset{Top: unit.Dp(28), Bottom: unit.Dp(24), Left: unit.Dp(42), Right: unit.Dp(28)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clippedLabel(gtx, m.theme, title, unit.Sp(17), palette.text, 1)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clippedLabel(gtx, m.theme, caption, unit.Sp(12), palette.muted, 2)
			}),
		)
	})
}

func documentOCRable(doc document.Document) bool {
	mimeType := strings.ToLower(doc.MimeType)
	return mimeType == "application/pdf" || strings.HasPrefix(mimeType, "image/")
}

func isImageDocument(doc document.Document) bool {
	return strings.HasPrefix(strings.ToLower(doc.MimeType), "image/")
}

func (m *model) layoutTagList(gtx layout.Context) layout.Dimensions {
	fillRect(gtx, image.Rectangle{Max: gtx.Constraints.Max}, palette.canvas)
	return layout.UniformInset(unit.Dp(28)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, m.theme, "Tags", unit.Sp(22), palette.text)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(18)}.Layout),
		}
		if len(m.snapshot.Tags) == 0 {
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, m.theme, "No records in this workspace.", unit.Sp(13), palette.muted)
			}))
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
		}
		for _, tag := range m.snapshot.Tags {
			tag := tag
			click := m.tagClicks[tag.Name]
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					bg := palette.panel
					if m.filterTag == tag.Name {
						bg = palette.cardSelected
					}
					rect := image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, m.ui(40))}
					fillRRect(gtx, rect, 8, bg)
					strokeRect(gtx, rect, 1, palette.border)
					leftCenterLabelAt(gtx, m.theme, rect, m.ui(12), tag.Name, unit.Sp(13), palette.text)
					return layout.Dimensions{Size: rect.Max}
				})
			}))
			children = append(children, layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

func (m *model) layoutJobList(gtx layout.Context) layout.Dimensions {
	rows := make([]string, 0, len(m.snapshot.Jobs))
	for _, job := range m.snapshot.Jobs {
		rows = append(rows, fmt.Sprintf("#%d doc:%d %s %s attempts:%d", job.ID, job.DocumentID, job.Kind, job.Status, job.Attempts))
	}
	return m.layoutRealList(gtx, "Jobs", rows)
}

func (m *model) layoutDoctor(gtx layout.Context) layout.Dimensions {
	rows := make([]string, 0, len(m.snapshot.Health.Issues)+4)
	rows = append(rows,
		fmt.Sprintf("checked documents: %d", m.snapshot.Health.CheckedDocs),
		fmt.Sprintf("checked blobs: %d", m.snapshot.Health.CheckedBlobs),
		fmt.Sprintf("checked derived: %d", m.snapshot.Health.CheckedDerived),
		fmt.Sprintf("checked jobs: %d", m.snapshot.Health.CheckedJobs),
	)
	for _, issue := range m.snapshot.Health.Issues {
		rows = append(rows, fmt.Sprintf("%s %s", issue.Severity, issue.Description))
	}
	return m.layoutRealList(gtx, "Doctor", rows)
}

func (m *model) layoutBackups(gtx layout.Context) layout.Dimensions {
	rows := make([]string, 0, len(m.snapshot.Backups))
	for _, backup := range m.snapshot.Backups {
		rows = append(rows, fmt.Sprintf("%s  %s  %s", backup.Name, backup.ModTime.Local().Format("2006-01-02 15:04"), humanSize(backup.Size)))
	}
	return m.layoutRealList(gtx, "Backups", rows)
}

func (m *model) layoutRealList(gtx layout.Context, title string, rows []string) layout.Dimensions {
	fillRect(gtx, image.Rectangle{Max: gtx.Constraints.Max}, palette.canvas)
	return layout.UniformInset(unit.Dp(28)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, m.theme, title, unit.Sp(22), palette.text)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(18)}.Layout),
		}
		if len(rows) == 0 {
			rows = []string{"No records in this workspace."}
		}
		for _, row := range rows {
			row := row
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				rect := image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, m.ui(40))}
				fillRRect(gtx, rect, 8, palette.panel)
				strokeRect(gtx, rect, 1, palette.border)
				return layout.Inset{Top: unit.Dp(10), Bottom: unit.Dp(8), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return label(gtx, m.theme, truncate(row, 120), unit.Sp(13), palette.text)
				})
			}))
			children = append(children, layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

func documentRows(cards []DocumentCard) []string {
	rows := make([]string, 0, len(cards))
	for _, card := range cards {
		tagText := "-"
		if len(card.Tags) > 0 {
			tagText = strings.Join(card.Tags, ", ")
		}
		rows = append(rows, fmt.Sprintf("#%d  %s  %s  %s", card.Document.ID, card.Document.DisplayName, card.Document.Status, tagText))
	}
	return rows
}

func (m *model) drawDotGrid(gtx layout.Context, rect image.Rectangle) {
	screenScale := m.boardScreenScaleValue()
	const (
		step   = 28
		offset = 22
	)
	minX := int(math.Floor(float64(m.board.ViewportX-float32(offset))/step))*step + offset
	minY := int(math.Floor(float64(m.board.ViewportY-float32(offset))/step))*step + offset
	maxX := int(math.Ceil(float64(m.board.ViewportX)+float64(rect.Dx())/float64(screenScale))) + step
	maxY := int(math.Ceil(float64(m.board.ViewportY)+float64(rect.Dy())/float64(screenScale))) + step
	dotSize := int(math.Round(float64(2 * screenScale)))
	if dotSize < 1 {
		dotSize = 1
	}
	if dotSize > 5 {
		dotSize = 5
	}
	for y := minY; y <= maxY; y += step {
		for x := minX; x <= maxX; x += step {
			p := m.boardToScreen(image.Pt(x, y))
			if p.X < rect.Min.X-dotSize || p.Y < rect.Min.Y-dotSize || p.X > rect.Max.X || p.Y > rect.Max.Y {
				continue
			}
			fillRect(gtx, image.Rect(p.X, p.Y, p.X+dotSize, p.Y+dotSize), palette.dot)
		}
	}
}

func (m *model) boardZoomValue() float32 {
	if m.board.Zoom <= 0 {
		return 1
	}
	return m.board.Zoom
}

func (m *model) boardScreenScaleValue() float32 {
	return m.boardZoomValue() * m.deviceDPScaleValue()
}

func (m *model) boardPointerInside(p image.Point) bool {
	if m.canvasRect.Empty() || !p.In(m.canvasRect) {
		return false
	}
	return !p.In(m.boardControlRect)
}

func (m *model) boardToScreen(p image.Point) image.Point {
	scale := m.boardScreenScaleValue()
	return image.Pt(
		m.canvasRect.Min.X+int((float32(p.X)-m.board.ViewportX)*scale),
		m.canvasRect.Min.Y+int((float32(p.Y)-m.board.ViewportY)*scale),
	)
}

func (m *model) screenToBoard(p image.Point) image.Point {
	scale := m.boardScreenScaleValue()
	return image.Pt(
		int(float32(p.X-m.canvasRect.Min.X)/scale+m.board.ViewportX),
		int(float32(p.Y-m.canvasRect.Min.Y)/scale+m.board.ViewportY),
	)
}

func (m *model) boardRectToScreen(rect image.Rectangle) image.Rectangle {
	min := m.boardToScreen(rect.Min)
	max := m.boardToScreen(rect.Max)
	return image.Rectangle{Min: min, Max: max}
}

func (m *model) drawCard(gtx layout.Context, node canvasNode) {
	rect := m.boardRectToScreen(node.Rect)
	if !rect.Overlaps(image.Rectangle{Max: gtx.Constraints.Max}) {
		return
	}

	scale := m.boardScreenScaleValue()
	transform := f32.AffineId().
		Scale(f32.Point{}, f32.Pt(scale, scale)).
		Offset(f32.Pt(float32(rect.Min.X), float32(rect.Min.Y)))
	defer op.Affine(transform).Push(gtx.Ops).Pop()
	gtx = m.boardContentContext(gtx)
	gtx.Constraints = layout.Exact(image.Pt(cardWidth, cardHeight))
	local := image.Rectangle{Max: image.Pt(cardWidth, cardHeight)}
	bg := palette.card
	border := palette.border
	if node.Card.Document.ID == m.selected {
		bg = palette.cardSelected
		border = palette.borderStrong
	}
	shadow := image.Rect(4, 6, local.Dx()+4, local.Dy()+6)
	fillRRect(gtx, shadow, 11, palette.shadow)
	fillRRect(gtx, local, 11, bg)
	strokeRRect(gtx, local, 11, 1, border)
	if node.Card.Document.ID == m.selected {
		strokeRRect(gtx, insetRect(local, 1), 10, 2, palette.borderStrong)
	}

	accent := mimeAccent(node.Card.Document.MimeType)
	fillRRect(gtx, image.Rect(0, 0, 7, local.Dy()), 10, accent)
	typeRect := image.Rect(18, 16, 58, 56)
	fillRRect(gtx, typeRect, 9, softForAccent(accent))
	centerLabelAt(gtx, m.theme, typeRect, fileKindLabel(node.Card.Document), unit.Sp(12), accent)

	clippedLabelAt(gtx, m.theme, image.Rect(70, 17, local.Dx()-16, 39), node.Card.Document.DisplayName, unit.Sp(16), palette.text)
	clippedLabelAt(gtx, m.theme, image.Rect(70, 43, local.Dx()-16, 61), shortMime(node.Card.Document.MimeType), unit.Sp(12), palette.muted)

	statusFG, statusBG := statusColors(node.Card.Document.Status)
	statusRect := image.Rect(18, 82, 96, 108)
	fillRRect(gtx, statusRect, 7, statusBG)
	centerLabelAt(gtx, m.theme, statusRect, string(node.Card.Document.Status), unit.Sp(11), statusFG)

	x := 104
	for _, tag := range node.Card.Tags {
		if x > local.Dx()-52 {
			break
		}
		w := 24 + len(tag)*7
		if x+w > local.Dx()-16 {
			w = local.Dx() - 16 - x
		}
		if w <= 18 {
			break
		}
		tagRect := image.Rect(x, 82, x+w, 108)
		fillRRect(gtx, tagRect, 7, palette.chip)
		centerLabelAt(gtx, m.theme, tagRect, truncate(tag, 13), unit.Sp(11), palette.muted)
		x += w + 6
	}

	footer := fmt.Sprintf("#%d", node.Card.Document.ID)
	clippedLabelAt(gtx, m.theme, image.Rect(18, 118, local.Dx()-16, 136), footer, unit.Sp(11), palette.muted)
}

func (m *model) boardContentContext(gtx layout.Context) layout.Context {
	gtx.Metric.PxPerDp = 1
	gtx.Metric.PxPerSp = 1
	return gtx
}

func (m *model) layoutStatus(gtx layout.Context) layout.Dimensions {
	fillRect(gtx, image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, m.ui(34))}, palette.panel)
	fillRect(gtx, image.Rect(0, 0, gtx.Constraints.Max.X, 1), palette.border)
	msg := statusDisplayText(m.status)
	col := palette.muted
	dot := palette.success
	if m.errText != "" {
		msg = statusDisplayText(m.errText)
		col = palette.danger
		dot = palette.danger
	} else if m.busy {
		col = palette.accent
		dot = palette.accent
	}
	return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(6), Left: unit.Dp(14), Right: unit.Dp(14)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				size := image.Pt(m.ui(7), m.ui(7))
				fillRRect(gtx, image.Rectangle{Max: size}, size.X/2, dot)
				return layout.Dimensions{Size: size}
			}),
			layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return clippedLabel(gtx, m.theme, msg, unit.Sp(12), col, 1)
			}),
			layout.Rigid(layout.Spacer{Width: unit.Dp(14)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, m.theme, "ON DEVICE  ·  v"+m.version, unit.Sp(10), palette.muted)
			}),
		)
	})
}

func statusDisplayText(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "Workspace ready"
	}
	for index, first := range value {
		width := len(string(first))
		return strings.ToUpper(string(first)) + value[index+width:]
	}
	return "Workspace ready"
}

func (m *model) layoutCommandOverlay(gtx layout.Context) layout.Dimensions {
	root := image.Rectangle{Max: gtx.Constraints.Max}
	fillRect(gtx, root, palette.scrim)

	width := root.Dx() - m.ui(96)
	if width > m.ui(780) {
		width = m.ui(780)
	}
	if width < m.ui(320) {
		width = root.Dx() - m.ui(28)
	}
	height := m.ui(340)
	if root.Dy() < m.ui(520) {
		height = root.Dy() - m.ui(96)
	}
	x := (root.Dx() - width) / 2
	y := m.ui(76)
	panel := image.Rect(x, y, x+width, y+height)
	fillRRect(gtx, panel, 8, palette.panel)
	strokeRect(gtx, panel, 1, palette.borderStrong)

	defer op.Offset(panel.Min).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(panel.Size())
	return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				rect := image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, m.ui(44))}
				fillRRect(gtx, rect, 8, palette.panelAlt)
				border, borderWidth := interactiveBorder(gtx, &m.command, palette.border)
				strokeRRect(gtx, insetRect(rect, borderWidth-1), 8, borderWidth, border)
				return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					editor := material.Editor(m.theme, &m.command, ":")
					editor.TextSize = unit.Sp(15)
					editor.Color = palette.text
					editor.HintColor = palette.muted
					dims := editor.Layout(gtx)
					if m.focusCmd {
						gtx.Execute(key.FocusCmd{Tag: &m.command})
						m.focusCmd = false
					}
					return dims
				})
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(14)}.Layout),
		}
		lines := commandHelpLines()
		for _, line := range lines {
			line := line
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, m.theme, line, unit.Sp(12), palette.muted)
			}))
			children = append(children, layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

func (m *model) layoutDeleteConfirmOverlay(gtx layout.Context) layout.Dimensions {
	root := image.Rectangle{Max: gtx.Constraints.Max}
	fillRect(gtx, root, palette.scrim)
	blocker := clip.Rect(root).Push(gtx.Ops)
	event.Op(gtx.Ops, &m.confirm.Tag)
	blocker.Pop()

	width := m.ui(430)
	if width > root.Dx()-m.ui(32) {
		width = root.Dx() - m.ui(32)
	}
	if width < m.ui(300) {
		width = m.ui(300)
	}
	height := m.ui(204)
	if m.confirm.MoveDataOpen {
		height = m.ui(232)
	} else if m.confirm.PermanentDeleteOpen {
		height = m.ui(246)
	} else if m.confirm.BackupDeleteOpen {
		height = m.ui(224)
	}
	x := (root.Dx() - width) / 2
	y := (root.Dy() - height) / 2
	panel := image.Rect(x, y, x+width, y+height)
	shadow := panel.Add(image.Pt(m.ui(3), m.ui(5)))
	fillRRect(gtx, shadow, 10, palette.shadow)
	fillRRect(gtx, panel, 10, palette.panel)
	strokeRRect(gtx, panel, 10, 1, palette.borderStrong)

	title := "Delete document?"
	subject := fmt.Sprintf("document %d", m.confirm.DocumentID)
	description := "This soft-deletes the selected document from the workspace."
	confirmText := "Delete"
	if m.confirm.MoveDataOpen {
		title = "Move data directory?"
		subject = m.confirm.MoveTarget
		description = "Koru will copy the workspace, verify copied files with SHA-256, then remove the old directory."
		confirmText = "Move"
	} else if m.confirm.BackupDeleteOpen {
		title = "Delete backup archive?"
		subject = filepath.Base(m.confirm.BackupPath)
		description = "This permanently removes the selected backup file. Documents in the current workspace are not changed."
		confirmText = "Delete archive"
	} else if m.confirm.PermanentDeleteOpen {
		title = "Permanently delete?"
		description = "This removes the trash record and its document metadata. Shared blob files are left for doctor/prune cleanup."
		confirmText = "Delete forever"
		card, ok := m.trashCardByID(m.confirm.DocumentID)
		if ok && card.Document.DisplayName != "" {
			subject = card.Document.DisplayName
		}
	} else {
		card, ok := m.cardByID(m.confirm.DocumentID)
		if ok && card.Document.DisplayName != "" {
			subject = card.Document.DisplayName
		}
	}

	defer op.Offset(panel.Min).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(panel.Size())
	return layout.UniformInset(unit.Dp(20)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, m.theme, title, unit.Sp(20), palette.text)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clippedLabel(gtx, m.theme, subject, unit.Sp(14), palette.text, 1)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clippedLabel(gtx, m.theme, description, unit.Sp(13), palette.muted, 3)
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: gtx.Constraints.Min}
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Dimensions{Size: gtx.Constraints.Min}
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return m.toolbarButton(gtx, &m.confirm.Cancel, "Cancel", 78, false, true)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						width := 78
						if m.confirm.BackupDeleteOpen {
							width = 122
						}
						if m.confirm.PermanentDeleteOpen {
							width = 132
						}
						if m.confirm.DeleteOpen || m.confirm.PermanentDeleteOpen || m.confirm.BackupDeleteOpen {
							return m.dangerButton(gtx, &m.confirm.Confirm, confirmText, width, true)
						}
						return m.toolbarButton(gtx, &m.confirm.Confirm, confirmText, width, true, true)
					}),
				)
			}),
		)
	})
}

func (m *model) layoutRestoreDialogOverlay(gtx layout.Context) layout.Dimensions {
	m.ensureRestoreClickables()
	root := image.Rectangle{Max: gtx.Constraints.Max}
	fillRect(gtx, root, palette.scrim)
	blocker := clip.Rect(root).Push(gtx.Ops)
	event.Op(gtx.Ops, &m.restore.Tag)
	blocker.Pop()

	width := m.ui(560)
	if width > root.Dx()-m.ui(32) {
		width = root.Dx() - m.ui(32)
	}
	if width < m.ui(340) {
		width = m.ui(340)
	}
	height := m.ui(430)
	x := (root.Dx() - width) / 2
	y := (root.Dy() - height) / 2
	panel := image.Rect(x, y, x+width, y+height)
	shadow := panel.Add(image.Pt(m.ui(3), m.ui(5)))
	fillRRect(gtx, shadow, 10, palette.shadow)
	fillRRect(gtx, panel, 10, palette.panel)
	strokeRRect(gtx, panel, 10, 1, palette.borderStrong)

	defer op.Offset(panel.Min).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(panel.Size())
	return layout.UniformInset(unit.Dp(20)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, m.theme, "Restore backup", unit.Sp(20), palette.text)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(5)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clippedLabel(gtx, m.theme, "Choose an archive and restore it into a separate folder.", unit.Sp(12), palette.muted, 1)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, m.theme, "Archive", unit.Sp(12), palette.muted)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(7)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.layoutRestoreBackupChoices(gtx)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(14)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, m.theme, "Target folder", unit.Sp(12), palette.muted)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(7)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				rect := image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, m.ui(44))}
				fillRRect(gtx, rect, 8, palette.panelAlt)
				border, borderWidth := interactiveBorder(gtx, &m.restore.Target, palette.border)
				strokeRRect(gtx, insetRect(rect, borderWidth-1), 8, borderWidth, border)
				return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					editor := material.Editor(m.theme, &m.restore.Target, "Folder path")
					editor.TextSize = unit.Sp(14)
					editor.Color = palette.text
					editor.HintColor = palette.muted
					gtx.Execute(key.FocusCmd{Tag: &m.restore.Target})
					return editor.Layout(gtx)
				})
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if m.errText != "" {
					return clippedLabel(gtx, m.theme, m.errText, unit.Sp(12), palette.danger, 1)
				}
				return clippedLabel(gtx, m.theme, "Existing non-empty folders are not overwritten from this dialog.", unit.Sp(12), palette.muted, 1)
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: gtx.Constraints.Min}
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Dimensions{Size: gtx.Constraints.Min}
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return m.toolbarButton(gtx, &m.restore.Cancel, "Cancel", 78, false, true)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return m.toolbarButton(gtx, &m.restore.Confirm, "Restore", 86, true, len(m.snapshot.Backups) > 0)
					}),
				)
			}),
		)
	})
}

func (m *model) layoutRestoreBackupChoices(gtx layout.Context) layout.Dimensions {
	if len(m.snapshot.Backups) == 0 {
		return m.emptyTablePanel(gtx, "No backup archives in this workspace.")
	}
	rows := len(m.snapshot.Backups)
	visibleRows := rows
	if visibleRows > 3 {
		visibleRows = 3
	}
	height := visibleRows*m.ui(54) - m.ui(6)
	if rows > 3 {
		height = m.ui(172)
	}
	if height < m.ui(48) {
		height = m.ui(48)
	}
	listSize := image.Pt(gtx.Constraints.Max.X, height)
	gtx.Constraints = layout.Exact(listSize)
	dims := m.restore.List.Layout(gtx, rows, func(gtx layout.Context, index int) layout.Dimensions {
		backup := m.snapshot.Backups[index]
		return layout.Inset{Bottom: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return m.restoreBackupChoice(gtx, backup)
		})
	})
	if rows > visibleRows {
		track := image.Rect(listSize.X-m.ui(6), m.ui(3), listSize.X-m.ui(2), listSize.Y-m.ui(3))
		m.drawScrollIndicator(gtx, track, m.restore.List.Position, m.ui(54))
	}
	return dims
}

func (m *model) drawScrollIndicator(gtx layout.Context, track image.Rectangle, pos layout.Position, rowStep int) {
	if track.Dx() <= 0 || track.Dy() <= 0 || pos.Length <= track.Dy() || rowStep <= 0 {
		return
	}
	fillRRect(gtx, track, track.Dx()/2, colorWithAlpha(palette.border, 120))
	visible := track.Dy()
	thumbH := visible * visible / pos.Length
	if minThumb := m.ui(26); thumbH < minThumb {
		thumbH = minThumb
	}
	if thumbH > visible {
		thumbH = visible
	}
	maxScroll := pos.Length - visible
	scroll := pos.First*rowStep - pos.Offset
	if scroll < 0 {
		scroll = 0
	}
	if scroll > maxScroll {
		scroll = maxScroll
	}
	thumbY := track.Min.Y
	if maxScroll > 0 && visible > thumbH {
		thumbY += int(float64(visible-thumbH) * float64(scroll) / float64(maxScroll))
	}
	thumb := image.Rect(track.Min.X, thumbY, track.Max.X, thumbY+thumbH)
	fillRRect(gtx, thumb, thumb.Dx()/2, palette.borderStrong)
}

func (m *model) restoreBackupChoice(gtx layout.Context, backup BackupEntry) layout.Dimensions {
	click := m.restore.BackupClicks[backup.Path]
	if click == nil {
		click = new(widget.Clickable)
		m.restore.BackupClicks[backup.Path] = click
	}
	return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		semantic.SelectedOp(m.restore.BackupPath == backup.Path).Add(gtx.Ops)
		size := image.Pt(gtx.Constraints.Max.X, m.ui(48))
		gtx.Constraints = layout.Exact(size)
		rect := image.Rectangle{Max: size}
		bg := palette.panelAlt
		border := palette.border
		if m.restore.BackupPath == backup.Path {
			bg = palette.cardSelected
			border = palette.borderStrong
		} else if click.Hovered() {
			bg = palette.chip
		}
		fillRRect(gtx, rect, 8, bg)
		border, borderWidth := interactiveBorder(gtx, click, border)
		strokeRRect(gtx, insetRect(rect, borderWidth-1), 8, borderWidth, border)
		return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(7), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return clippedLabel(gtx, m.theme, backup.Name, unit.Sp(13), palette.text, 1)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					meta := fmt.Sprintf("%s  %s", backup.ModTime.Local().Format("2006-01-02 15:04"), humanSize(backup.Size))
					return clippedLabel(gtx, m.theme, meta, unit.Sp(12), palette.muted, 1)
				}),
			)
		})
	})
}

func (m *model) layoutMoveDataDialogOverlay(gtx layout.Context) layout.Dimensions {
	root := image.Rectangle{Max: gtx.Constraints.Max}
	fillRect(gtx, root, palette.scrim)
	blocker := clip.Rect(root).Push(gtx.Ops)
	event.Op(gtx.Ops, &m.moveDialog.Tag)
	blocker.Pop()

	width := m.ui(520)
	if width > root.Dx()-m.ui(32) {
		width = root.Dx() - m.ui(32)
	}
	if width < m.ui(340) {
		width = m.ui(340)
	}
	height := m.ui(260)
	x := (root.Dx() - width) / 2
	y := (root.Dy() - height) / 2
	panel := image.Rect(x, y, x+width, y+height)
	shadow := panel.Add(image.Pt(m.ui(3), m.ui(5)))
	fillRRect(gtx, shadow, 10, palette.shadow)
	fillRRect(gtx, panel, 10, palette.panel)
	strokeRRect(gtx, panel, 10, 1, palette.borderStrong)

	defer op.Offset(panel.Min).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(panel.Size())
	return layout.UniformInset(unit.Dp(20)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, m.theme, "Move data directory", unit.Sp(20), palette.text)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clippedLabel(gtx, m.theme, "Pick a target path. Koru will copy, verify hashes, then switch folders after confirmation.", unit.Sp(12), palette.muted, 2)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				rect := image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, m.ui(44))}
				fillRRect(gtx, rect, 8, palette.panelAlt)
				border, borderWidth := interactiveBorder(gtx, &m.moveDialog.Target, palette.border)
				strokeRRect(gtx, insetRect(rect, borderWidth-1), 8, borderWidth, border)
				return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					editor := material.Editor(m.theme, &m.moveDialog.Target, "New data folder")
					editor.TextSize = unit.Sp(14)
					editor.Color = palette.text
					editor.HintColor = palette.muted
					gtx.Execute(key.FocusCmd{Tag: &m.moveDialog.Target})
					return editor.Layout(gtx)
				})
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if m.errText != "" {
					return clippedLabel(gtx, m.theme, m.errText, unit.Sp(12), palette.danger, 1)
				}
				return clippedLabel(gtx, m.theme, "Native folder picker is not exposed by Gio explorer; this avoids the old fallback loop.", unit.Sp(12), palette.muted, 1)
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: gtx.Constraints.Min}
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Dimensions{Size: gtx.Constraints.Min}
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return m.toolbarButton(gtx, &m.moveDialog.Cancel, "Cancel", 78, false, true)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return m.toolbarButton(gtx, &m.moveDialog.Confirm, "Review", 78, true, true)
					}),
				)
			}),
		)
	})
}

func (m *model) layoutTagDialogOverlay(gtx layout.Context) layout.Dimensions {
	m.ensureTagDialogClickables()
	root := image.Rectangle{Max: gtx.Constraints.Max}
	fillRect(gtx, root, palette.scrim)
	blocker := clip.Rect(root).Push(gtx.Ops)
	event.Op(gtx.Ops, &m.tagDialog.Tag)
	blocker.Pop()

	width := m.ui(460)
	if width > root.Dx()-m.ui(32) {
		width = root.Dx() - m.ui(32)
	}
	if width < m.ui(320) {
		width = m.ui(320)
	}
	height := m.ui(366)
	x := (root.Dx() - width) / 2
	y := (root.Dy() - height) / 2
	panel := image.Rect(x, y, x+width, y+height)
	shadow := panel.Add(image.Pt(m.ui(3), m.ui(5)))
	fillRRect(gtx, shadow, 10, palette.shadow)
	fillRRect(gtx, panel, 10, palette.panel)
	strokeRRect(gtx, panel, 10, 1, palette.borderStrong)

	name := fmt.Sprintf("document %d", m.tagDialog.DocumentID)
	currentTags := []string(nil)
	if card, ok := m.cardByID(m.tagDialog.DocumentID); ok {
		if card.Document.DisplayName != "" {
			name = card.Document.DisplayName
		}
		currentTags = card.Tags
	}
	suggestions := m.tagDialogSuggestions(4)

	defer op.Offset(panel.Min).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(panel.Size())
	return layout.UniformInset(unit.Dp(20)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, m.theme, "Add tag", unit.Sp(20), palette.text)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clippedLabel(gtx, m.theme, name, unit.Sp(13), palette.muted, 1)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				rect := image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, m.ui(46))}
				fillRRect(gtx, rect, 8, palette.panelAlt)
				border, borderWidth := interactiveBorder(gtx, &m.tagDialog.Editor, palette.border)
				strokeRRect(gtx, insetRect(rect, borderWidth-1), 8, borderWidth, border)
				return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					editor := material.Editor(m.theme, &m.tagDialog.Editor, "Tag name")
					editor.TextSize = unit.Sp(15)
					editor.Color = palette.text
					editor.HintColor = palette.muted
					gtx.Execute(key.FocusCmd{Tag: &m.tagDialog.Editor})
					return editor.Layout(gtx)
				})
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if m.errText == "" {
					return clippedLabel(gtx, m.theme, "Tags normalize to lowercase slugs.", unit.Sp(12), palette.muted, 1)
				}
				return clippedLabel(gtx, m.theme, m.errText, unit.Sp(12), palette.danger, 1)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(14)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, m.theme, "Current tags", unit.Sp(12), palette.muted)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(7)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.layoutRemovableTagChips(gtx, currentTags)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(14)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, m.theme, "Suggested tags", unit.Sp(12), palette.muted)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(7)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.layoutSuggestedTagChips(gtx, suggestions)
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: gtx.Constraints.Min}
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Dimensions{Size: gtx.Constraints.Min}
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return m.toolbarButton(gtx, &m.tagDialog.Cancel, "Cancel", 78, false, true)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return m.toolbarButton(gtx, &m.tagDialog.Confirm, "Add", 64, true, true)
					}),
				)
			}),
		)
	})
}

func (m *model) layoutStaticTagChips(gtx layout.Context, tags []string, empty string) layout.Dimensions {
	if len(tags) == 0 {
		return clippedLabel(gtx, m.theme, empty, unit.Sp(12), palette.muted, 1)
	}
	children := make([]layout.FlexChild, 0, len(tags)*2)
	for i, tag := range tags {
		if i == 4 {
			break
		}
		tag := tag
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.staticTagChip(gtx, tag)
		}))
		if i < len(tags)-1 && i < 3 {
			children = append(children, layout.Rigid(layout.Spacer{Width: unit.Dp(7)}.Layout))
		}
	}
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
}

func (m *model) layoutRemovableTagChips(gtx layout.Context, tags []string) layout.Dimensions {
	if len(tags) == 0 {
		return clippedLabel(gtx, m.theme, "No tags yet.", unit.Sp(12), palette.muted, 1)
	}
	children := make([]layout.FlexChild, 0, len(tags)*2)
	for i, tag := range tags {
		if i == 4 {
			break
		}
		tag := document.NormalizeTagName(tag)
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.removableTagChip(gtx, tag)
		}))
		if i < len(tags)-1 && i < 3 {
			children = append(children, layout.Rigid(layout.Spacer{Width: unit.Dp(7)}.Layout))
		}
	}
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
}

func (m *model) layoutSuggestedTagChips(gtx layout.Context, tags []string) layout.Dimensions {
	if len(tags) == 0 {
		return clippedLabel(gtx, m.theme, "No matching saved tags.", unit.Sp(12), palette.muted, 1)
	}
	children := make([]layout.FlexChild, 0, len(tags)*2)
	for i, tag := range tags {
		tag := tag
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.suggestedTagChip(gtx, tag)
		}))
		if i < len(tags)-1 {
			children = append(children, layout.Rigid(layout.Spacer{Width: unit.Dp(7)}.Layout))
		}
	}
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
}

func (m *model) staticTagChip(gtx layout.Context, text string) layout.Dimensions {
	size := image.Pt(m.tagChipWidth(text), m.ui(28))
	gtx.Constraints = layout.Exact(size)
	rect := image.Rectangle{Max: size}
	fillRRect(gtx, rect, 7, palette.chip)
	strokeRRect(gtx, rect, 7, 1, palette.border)
	centerLabelAt(gtx, m.theme, rect, truncate(text, 16), unit.Sp(11), palette.muted)
	return layout.Dimensions{Size: size}
}

func (m *model) removableTagChip(gtx layout.Context, text string) layout.Dimensions {
	click := m.tagDialog.Removals[text]
	if click == nil {
		click = new(widget.Clickable)
		m.tagDialog.Removals[text] = click
	}
	return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		labelText := truncate(text, 14) + " x"
		size := image.Pt(m.tagChipWidth(labelText), m.ui(30))
		gtx.Constraints = layout.Exact(size)
		rect := image.Rectangle{Max: size}
		bg := palette.chip
		border := palette.border
		if click.Pressed() {
			bg = palette.dangerSoft
			border = palette.danger
		} else if click.Hovered() {
			bg = palette.cardSelected
		}
		fillRRect(gtx, rect, 7, bg)
		border, borderWidth := interactiveBorder(gtx, click, border)
		strokeRRect(gtx, insetRect(rect, borderWidth-1), 7, borderWidth, border)
		centerLabelAt(gtx, m.theme, rect, labelText, unit.Sp(11), palette.text)
		return layout.Dimensions{Size: size}
	})
}

func (m *model) suggestedTagChip(gtx layout.Context, text string) layout.Dimensions {
	click := m.tagDialog.Suggestions[text]
	if click == nil {
		click = new(widget.Clickable)
		m.tagDialog.Suggestions[text] = click
	}
	return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		size := image.Pt(m.tagChipWidth(text), m.ui(30))
		gtx.Constraints = layout.Exact(size)
		rect := image.Rectangle{Max: size}
		bg := palette.panelAlt
		border := palette.border
		if click.Pressed() {
			bg = palette.accentSoft
			border = palette.borderStrong
		} else if click.Hovered() {
			bg = palette.cardSelected
		}
		fillRRect(gtx, rect, 7, bg)
		border, borderWidth := interactiveBorder(gtx, click, border)
		strokeRRect(gtx, insetRect(rect, borderWidth-1), 7, borderWidth, border)
		centerLabelAt(gtx, m.theme, rect, truncate(text, 16), unit.Sp(11), palette.text)
		return layout.Dimensions{Size: size}
	})
}

func (m *model) tagChipWidth(text string) int {
	width := 28 + len(text)*7
	if width < 56 {
		width = 56
	}
	if width > 136 {
		width = 136
	}
	return m.ui(width)
}

func (m *model) layoutInspector(gtx layout.Context) layout.Dimensions {
	fillRect(gtx, image.Rectangle{Max: gtx.Constraints.Max}, palette.panelAlt)
	fillRect(gtx, image.Rect(0, 0, 1, gtx.Constraints.Max.Y), palette.border)

	card, ok := m.selectedCard()
	return layout.UniformInset(unit.Dp(20)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		if !ok {
			return label(gtx, m.theme, "No document selected", unit.Sp(16), palette.muted)
		}
		doc := card.Document
		statusFG, statusBG := statusColors(doc.Status)
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, m.theme, "Selected document", unit.Sp(12), palette.muted)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(7)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clippedLabel(gtx, m.theme, doc.DisplayName, unit.Sp(20), palette.text, 2)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						size := image.Pt(m.ui(112), m.ui(30))
						gtx.Constraints = layout.Exact(size)
						rect := image.Rectangle{Max: size}
						fillRRect(gtx, rect, 8, statusBG)
						centerLabelAt(gtx, m.theme, rect, string(doc.Status), unit.Sp(12), statusFG)
						return layout.Dimensions{Size: size}
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Dimensions{Size: gtx.Constraints.Min}
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						text := "Details"
						if m.showDetails {
							text = "Preview"
						}
						return m.toolbarButton(gtx, &m.detailsBtn, text, 82, false, true)
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				count := 3
				if m.showDetails {
					count = 4
				}
				return m.inspectorList.Layout(gtx, count, func(gtx layout.Context, index int) layout.Dimensions {
					var dims layout.Dimensions
					switch index {
					case 0:
						dims = m.layoutInspectorPreview(gtx, card)
					case 1:
						dims = m.layoutInspectorBlock(gtx, m.inspectorSummaryRows(card))
					case 2:
						if m.showDetails {
							dims = m.layoutInspectorDetails(gtx, card)
						} else {
							dims = m.layoutInspectorDanger(gtx)
						}
					default:
						dims = m.layoutInspectorDanger(gtx)
					}
					return layout.Inset{Bottom: unit.Dp(14)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return dims
					})
				})
			}),
		)
	})
}

func (m *model) layoutInspectorPreview(gtx layout.Context, card DocumentCard) layout.Dimensions {
	height := m.ui(252)
	size := image.Pt(gtx.Constraints.Max.X, height)
	gtx.Constraints = layout.Exact(size)
	rect := image.Rectangle{Max: size}
	fillRRect(gtx, rect, 12, palette.panel)
	strokeRRect(gtx, rect, 12, 1, palette.border)
	layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		accent := mimeAccent(card.Document.MimeType)
		previewTitle, previewSource, preview := inspectorPreviewContent(card)
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						icon := image.Rectangle{Max: image.Pt(m.ui(86), m.ui(86))}
						fillRRect(gtx, icon, 14, softForAccent(accent))
						strokeRRect(gtx, icon, 14, 1, accent)
						centerLabelAt(gtx, m.theme, icon, fileKindLabel(card.Document), unit.Sp(16), accent)
						return layout.Dimensions{Size: icon.Max}
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(14)}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return clippedLabel(gtx, m.theme, previewTitle, unit.Sp(14), palette.text, 1)
							}),
							layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return clippedLabel(gtx, m.theme, shortMime(card.Document.MimeType)+"  "+humanSize(card.StoredObject.StoredSize), unit.Sp(13), palette.muted, 1)
							}),
							layout.Rigid(layout.Spacer{Height: unit.Dp(5)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								meta := previewSource + "  " + card.Document.ImportedAt.Local().Format("2006-01-02 15:04")
								return clippedLabel(gtx, m.theme, meta, unit.Sp(12), palette.muted, 1)
							}),
						)
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(14)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				box := image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, m.ui(104))}
				fillRRect(gtx, box, 10, palette.panelAlt)
				strokeRRect(gtx, box, 10, 1, palette.border)
				return layout.Inset{Top: unit.Dp(10), Bottom: unit.Dp(10), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return clippedLabel(gtx, m.theme, preview, unit.Sp(13), palette.text, 5)
				})
			}),
		)
	})
	return layout.Dimensions{Size: size}
}

func inspectorPreviewContent(card DocumentCard) (string, string, string) {
	ocr := compactWhitespace(card.OCRPreview)
	searchText := compactWhitespace(card.SearchPreview)
	switch {
	case ocr != "" && isImageDocument(card.Document):
		return "Image OCR preview", "OCR cache", truncate(ocr, 420)
	case ocr != "":
		return "OCR preview", "OCR cache", truncate(ocr, 420)
	case searchText != "":
		return "Indexed text preview", "Search index", truncate(searchText, 420)
	case card.Document.Status == document.StatusProcessing:
		return "OCR processing", "Background job", "OCR is still running. The preview will update when the job finishes."
	case documentOCRable(card.Document):
		return "No OCR preview yet", "PDF/image", "Use Re-OCR from the document table if this file should contain readable text."
	default:
		return "No text preview", "Stored file", "Koru has metadata for this file, but no extracted text preview is available yet."
	}
}

func (m *model) inspectorSummaryRows(card DocumentCard) []inspectorRow {
	tags := "-"
	if len(card.Tags) > 0 {
		tags = strings.Join(card.Tags, ", ")
	}
	return []inspectorRow{
		{"Type", shortMime(card.Document.MimeType)},
		{"Size", humanSize(card.StoredObject.StoredSize)},
		{"Imported", card.Document.ImportedAt.Local().Format("2006-01-02 15:04")},
		{"Modified", card.Document.UpdatedAt.Local().Format("2006-01-02 15:04")},
		{"Tags", truncate(tags, 48)},
		{"Links", fmt.Sprintf("%d", linkedDocuments(m.snapshot.Graph, card.Document.ID))},
	}
}

func (m *model) layoutInspectorDetails(gtx layout.Context, card DocumentCard) layout.Dimensions {
	docJobs := jobsForDocument(m.snapshot.Jobs, card.Document.ID)
	ocrText := compactWhitespace(card.OCRPreview)
	if ocrText == "" {
		ocrText = "none"
	}
	children := make([]layout.FlexChild, 0, 4)
	if len(docJobs) > 0 {
		rows := make([]inspectorRow, 0, len(docJobs))
		for _, job := range docJobs {
			rows = append(rows, inspectorRow{
				Label: strings.ToUpper(string(job.Kind)),
				Value: fmt.Sprintf("%s  attempts:%d", job.Status, job.Attempts),
			})
		}
		children = append(children,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.layoutInspectorBlock(gtx, rows)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(14)}.Layout),
		)
	}
	children = append(children,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return m.layoutInspectorBlock(gtx, []inspectorRow{
				{"ID", fmt.Sprintf("#%d", card.Document.ID)},
				{"Stored", truncate(card.StoredObject.RelativePath, 42)},
				{"Compression", string(card.StoredObject.Compression)},
				{"Encryption", string(card.StoredObject.Encryption)},
				{"Updated", card.Document.UpdatedAt.Local().Format("2006-01-02 15:04")},
				{"OCR", truncate(ocrText, 72)},
			})
		}),
	)
	_, source, preview := inspectorPreviewContent(card)
	if strings.TrimSpace(card.OCRPreview) != "" || strings.TrimSpace(card.SearchPreview) != "" {
		children = append(children,
			layout.Rigid(layout.Spacer{Height: unit.Dp(14)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.layoutInspectorTextBlock(gtx, "Preview text", source, preview)
			}),
		)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
}

func (m *model) layoutInspectorTextBlock(gtx layout.Context, title, source, body string) layout.Dimensions {
	height := m.ui(158)
	size := image.Pt(gtx.Constraints.Max.X, height)
	gtx.Constraints = layout.Exact(size)
	rect := image.Rectangle{Max: size}
	fillRRect(gtx, rect, 10, palette.panel)
	strokeRRect(gtx, rect, 10, 1, palette.border)
	layout.UniformInset(unit.Dp(12)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return clippedLabel(gtx, m.theme, title, unit.Sp(13), palette.text, 1)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return clippedLabel(gtx, m.theme, source, unit.Sp(11), palette.muted, 1)
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(9)}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return clippedLabel(gtx, m.theme, body, unit.Sp(12), palette.text, 6)
			}),
		)
	})
	return layout.Dimensions{Size: size}
}

func (m *model) layoutInspectorDanger(gtx layout.Context) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, m.ui(72))
	gtx.Constraints = layout.Exact(size)
	rect := image.Rectangle{Max: size}
	fillRRect(gtx, rect, 10, palette.panel)
	strokeRRect(gtx, rect, 10, 1, palette.dangerSoft)
	layout.Inset{Top: unit.Dp(14), Bottom: unit.Dp(14), Left: unit.Dp(14), Right: unit.Dp(14)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return label(gtx, m.theme, "Document", unit.Sp(12), palette.muted)
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(3)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return label(gtx, m.theme, "Soft delete", unit.Sp(13), palette.text)
					}),
				)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return m.dangerButton(gtx, &m.inspectDel, "Delete", 76, true)
			}),
		)
	})
	return layout.Dimensions{Size: size}
}

type inspectorRow struct {
	Label string
	Value string
}

func (m *model) layoutInspectorBlock(gtx layout.Context, rows []inspectorRow) layout.Dimensions {
	rowHeight := m.ui(32)
	blockHeight := len(rows)*rowHeight + m.ui(22)
	block := image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, blockHeight)}
	fillRRect(gtx, block, 10, palette.panel)
	strokeRRect(gtx, block, 10, 1, palette.border)
	gtx.Constraints = layout.Exact(block.Size())
	layout.UniformInset(unit.Dp(12)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		children := make([]layout.FlexChild, 0, len(rows)*2)
		for _, row := range rows {
			row := row
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.Y = rowHeight - m.ui(6)
				gtx.Constraints.Max.Y = rowHeight - m.ui(6)
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = m.ui(82)
						gtx.Constraints.Max.X = m.ui(82)
						return clippedLabel(gtx, m.theme, row.Label, unit.Sp(12), palette.muted, 1)
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return clippedLabel(gtx, m.theme, row.Value, unit.Sp(13), palette.text, 1)
					}),
				)
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
	return layout.Dimensions{Size: block.Size()}
}

func linkedDocuments(graph document.Graph, documentID int64) int {
	seen := map[int64]bool{}
	for _, edge := range graph.Edges {
		if edge.FromDocumentID == documentID {
			seen[edge.ToDocumentID] = true
		}
		if edge.ToDocumentID == documentID {
			seen[edge.FromDocumentID] = true
		}
	}
	return len(seen)
}

func shortMime(value string) string {
	if value == "" {
		return "unknown"
	}
	if idx := strings.Index(value, ";"); idx >= 0 {
		value = value[:idx]
	}
	return truncate(value, 24)
}

func compactWhitespace(value string) string {
	return strings.Join(strings.Fields(value), " ")
}
