package frontend

import (
	"context"
	"fmt"
	"image"
	"strings"
	"time"

	"koru/internal/document"
	"koru/internal/store/jobs"

	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type navItem string

const (
	defaultDesktopVersion = "devel"

	navBoard    navItem = "Board"
	navDocs     navItem = "Documents"
	navTrash    navItem = "Trash"
	navStatus   navItem = "Status"
	navBackups  navItem = "Backups"
	navSettings navItem = "Settings"
	navAbout    navItem = "About"
)

var navItems = []navItem{
	navBoard,
	navDocs,
	navTrash,
	navStatus,
	navBackups,
	navSettings,
	navAbout,
}

type navSection struct {
	Label string
	Items []navItem
}

var navSections = []navSection{
	{Label: "LIBRARY", Items: []navItem{navBoard, navDocs, navTrash}},
	{Label: "WORKSPACE", Items: []navItem{navStatus, navBackups}},
	{Label: "KORU", Items: []navItem{navSettings, navAbout}},
}

type model struct {
	cfg        Config
	theme      *material.Theme
	controller *ActionController
	snapshot   Snapshot
	version    string

	activeNav navItem
	selected  int64
	status    string
	errText   string
	busy      bool

	search           widget.Editor
	command          widget.Editor
	commandOpen      bool
	commandHelp      bool
	focusSearch      bool
	focusCmd         bool
	confirm          confirmState
	tagDialog        tagDialogState
	restore          restoreDialogState
	moveDialog       moveDialogState
	reload           widget.Clickable
	importBtn        widget.Clickable
	onboardingImport widget.Clickable
	emptyClear       widget.Clickable
	docsImport       widget.Clickable
	openBtn          widget.Clickable
	exportBtn        widget.Clickable
	tagBtn           widget.Clickable
	deleteBtn        widget.Clickable
	backupBtn        widget.Clickable
	doctorBtn        widget.Clickable
	centerBtn        widget.Clickable
	zoomOutBtn       widget.Clickable
	zoomInBtn        widget.Clickable
	chromeMin        widget.Clickable
	chromeMax        widget.Clickable
	chromeClose      widget.Clickable
	detailsBtn       widget.Clickable
	inspectDel       widget.Clickable
	restoreBtn       widget.Clickable
	openBackups      widget.Clickable
	aboutGitHub      widget.Clickable
	aboutLinkedIn    widget.Clickable
	aboutInstagram   widget.Clickable
	nav              map[navItem]*widget.Clickable
	tagClicks        map[string]*widget.Clickable
	docRows          map[int64]*widget.Clickable
	docTagBtns       map[int64]*widget.Clickable
	docOCRBtns       map[int64]*widget.Clickable
	trashRows        map[int64]*widget.Clickable
	trashRestore     map[int64]*widget.Clickable
	trashDelete      map[int64]*widget.Clickable
	backupDel        map[string]*widget.Clickable
	settings         settingsControls

	filterTag          string
	uiScale            float32
	deviceDPScale      float32
	deviceSPScale      float32
	showDetails        bool
	inspectorList      layout.List
	settingsList       layout.List
	statusList         layout.List
	statusJobsList     layout.List
	statusTagsList     layout.List
	backupList         layout.List
	trashList          layout.List
	centerOnFirstBoard bool
	lastNodes          []canvasNode
	board              boardState
	boardTag           struct{}
	boardControlRect   image.Rectangle
	dropTag            struct{}
	canvasRect         image.Rectangle
	actionResults      chan actionResult
	liveReloadInFlight bool
	nextLiveReload     time.Time
	toast              toastState
	dropFeedback       dropFeedbackState
	closeRequested     bool
}

type confirmState struct {
	DeleteOpen          bool
	PermanentDeleteOpen bool
	BackupDeleteOpen    bool
	MoveDataOpen        bool
	DocumentID          int64
	BackupPath          string
	MoveTarget          string
	Cancel              widget.Clickable
	Confirm             widget.Clickable
	Tag                 struct{}
}

type tagDialogState struct {
	Open        bool
	DocumentID  int64
	Editor      widget.Editor
	Cancel      widget.Clickable
	Confirm     widget.Clickable
	Suggestions map[string]*widget.Clickable
	Removals    map[string]*widget.Clickable
	Tag         struct{}
}

type restoreDialogState struct {
	Open         bool
	BackupPath   string
	Target       widget.Editor
	List         layout.List
	Cancel       widget.Clickable
	Confirm      widget.Clickable
	BackupClicks map[string]*widget.Clickable
	Tag          struct{}
}

type moveDialogState struct {
	Open    bool
	Target  widget.Editor
	Cancel  widget.Clickable
	Confirm widget.Clickable
	Tag     struct{}
}

type boardState struct {
	ViewportX    float32
	ViewportY    float32
	Zoom         float32
	Layout       layoutMode
	ShowAllEdges bool
	Drag         dragState
}

type toastState struct {
	Text  string
	Until time.Time
}

type dropFeedbackState struct {
	Active  bool
	Started time.Time
	Until   time.Time
	MIME    string
}

func newModel(ctx context.Context, cfg Config) (*model, error) {
	snapshot, err := LoadSnapshot(ctx, cfg)
	if err != nil {
		return nil, err
	}
	prefs := loadDesktopPreferences(dataDir(cfg))

	m := &model{
		cfg:                cfg,
		theme:              material.NewTheme(),
		controller:         NewActionController(cfg),
		snapshot:           snapshot,
		version:            desktopVersionFor(cfg),
		activeNav:          navBoard,
		status:             fmt.Sprintf("Workspace ready · %d documents · stored locally", len(snapshot.Documents)),
		nav:                make(map[navItem]*widget.Clickable, len(navItems)),
		tagClicks:          make(map[string]*widget.Clickable),
		docRows:            make(map[int64]*widget.Clickable),
		docTagBtns:         make(map[int64]*widget.Clickable),
		docOCRBtns:         make(map[int64]*widget.Clickable),
		trashRows:          make(map[int64]*widget.Clickable),
		trashRestore:       make(map[int64]*widget.Clickable),
		trashDelete:        make(map[int64]*widget.Clickable),
		backupDel:          make(map[string]*widget.Clickable),
		actionResults:      make(chan actionResult, 4),
		uiScale:            prefs.UIScale,
		centerOnFirstBoard: true,
		board: boardState{
			Zoom:         prefs.Zoom,
			Layout:       prefs.Layout,
			ShowAllEdges: prefs.ShowAllEdges,
		},
	}
	m.inspectorList.Axis = layout.Vertical
	m.settingsList.Axis = layout.Vertical
	m.statusList.Axis = layout.Vertical
	m.statusJobsList.Axis = layout.Vertical
	m.statusTagsList.Axis = layout.Vertical
	m.backupList.Axis = layout.Vertical
	m.trashList.Axis = layout.Vertical
	m.search.SingleLine = true
	m.search.Submit = true
	m.command.SingleLine = true
	m.command.Submit = true
	m.tagDialog.Editor.SingleLine = true
	m.tagDialog.Editor.Submit = true
	m.tagDialog.Suggestions = make(map[string]*widget.Clickable)
	m.tagDialog.Removals = make(map[string]*widget.Clickable)
	m.restore.Target.SingleLine = true
	m.restore.Target.Submit = true
	m.restore.List.Axis = layout.Vertical
	m.restore.BackupClicks = make(map[string]*widget.Clickable)
	m.moveDialog.Target.SingleLine = true
	m.moveDialog.Target.Submit = true
	for _, item := range navItems {
		click := new(widget.Clickable)
		m.nav[item] = click
	}
	m.ensureSelection()
	m.ensureTagClickables()
	m.ensureDocumentClickables()
	m.ensureTrashClickables()
	return m, nil
}

func desktopVersionFor(cfg Config) string {
	version := strings.TrimSpace(cfg.Version)
	if version == "" {
		return defaultDesktopVersion
	}
	return strings.TrimPrefix(version, "v")
}

func (m *model) reloadSnapshot(ctx context.Context) {
	snapshot, err := LoadSnapshot(ctx, m.cfg)
	if err != nil {
		m.errText = err.Error()
		return
	}
	m.snapshot = snapshot
	m.errText = ""
	m.status = fmt.Sprintf("reloaded %d documents", len(snapshot.Documents))
	m.ensureSelection()
	m.ensureTagClickables()
	m.ensureDocumentClickables()
	m.ensureTrashClickables()
}

func (m *model) ensureSelection() {
	if len(m.visibleDocuments()) == 0 {
		m.selected = 0
		return
	}
	for _, card := range m.visibleDocuments() {
		if card.Document.ID == m.selected {
			return
		}
	}
	m.selected = m.visibleDocuments()[0].Document.ID
}

func (m *model) ensureTagClickables() {
	for _, tag := range m.snapshot.Tags {
		if _, ok := m.tagClicks[tag.Name]; !ok {
			m.tagClicks[tag.Name] = new(widget.Clickable)
		}
	}
}

func (m *model) ensureTagDialogClickables() {
	if m.tagDialog.Suggestions == nil {
		m.tagDialog.Suggestions = make(map[string]*widget.Clickable)
	}
	if m.tagDialog.Removals == nil {
		m.tagDialog.Removals = make(map[string]*widget.Clickable)
	}
	for _, tag := range m.snapshot.Tags {
		name := document.NormalizeTagName(tag.Name)
		if name == "" {
			continue
		}
		if _, ok := m.tagDialog.Suggestions[name]; !ok {
			m.tagDialog.Suggestions[name] = new(widget.Clickable)
		}
	}
	if card, ok := m.cardByID(m.tagDialog.DocumentID); ok {
		for _, tag := range card.Tags {
			name := document.NormalizeTagName(tag)
			if name == "" {
				continue
			}
			if _, ok := m.tagDialog.Removals[name]; !ok {
				m.tagDialog.Removals[name] = new(widget.Clickable)
			}
		}
	}
}

func (m *model) ensureDocumentClickables() {
	if m.docRows == nil {
		m.docRows = make(map[int64]*widget.Clickable)
	}
	if m.docTagBtns == nil {
		m.docTagBtns = make(map[int64]*widget.Clickable)
	}
	if m.docOCRBtns == nil {
		m.docOCRBtns = make(map[int64]*widget.Clickable)
	}
	for _, card := range m.snapshot.Documents {
		id := card.Document.ID
		if _, ok := m.docRows[id]; !ok {
			m.docRows[id] = new(widget.Clickable)
		}
		if _, ok := m.docTagBtns[id]; !ok {
			m.docTagBtns[id] = new(widget.Clickable)
		}
		if _, ok := m.docOCRBtns[id]; !ok {
			m.docOCRBtns[id] = new(widget.Clickable)
		}
	}
}

func (m *model) ensureTrashClickables() {
	if m.trashRows == nil {
		m.trashRows = make(map[int64]*widget.Clickable)
	}
	if m.trashRestore == nil {
		m.trashRestore = make(map[int64]*widget.Clickable)
	}
	if m.trashDelete == nil {
		m.trashDelete = make(map[int64]*widget.Clickable)
	}
	for _, card := range m.snapshot.Trash {
		id := card.Document.ID
		if _, ok := m.trashRows[id]; !ok {
			m.trashRows[id] = new(widget.Clickable)
		}
		if _, ok := m.trashRestore[id]; !ok {
			m.trashRestore[id] = new(widget.Clickable)
		}
		if _, ok := m.trashDelete[id]; !ok {
			m.trashDelete[id] = new(widget.Clickable)
		}
	}
}

func (m *model) tagDialogSuggestions(limit int) []string {
	if limit <= 0 {
		return nil
	}
	input := document.NormalizeTagName(m.tagDialog.Editor.Text())
	current := map[string]bool{}
	if card, ok := m.cardByID(m.tagDialog.DocumentID); ok {
		for _, tag := range card.Tags {
			current[document.NormalizeTagName(tag)] = true
		}
	}
	out := make([]string, 0, limit)
	seen := map[string]bool{}
	for _, tag := range m.snapshot.Tags {
		name := document.NormalizeTagName(tag.Name)
		if name == "" || current[name] || seen[name] {
			continue
		}
		if input != "" && !strings.Contains(name, input) {
			continue
		}
		out = append(out, name)
		seen[name] = true
		if len(out) == limit {
			break
		}
	}
	return out
}

func (m *model) visibleDocuments() []DocumentCard {
	query := strings.TrimSpace(strings.ToLower(m.search.Text()))
	out := make([]DocumentCard, 0, len(m.snapshot.Documents))
	for _, card := range m.snapshot.Documents {
		if m.filterTag != "" && !cardHasTag(card, m.filterTag) {
			continue
		}
		if query != "" && !documentMatches(card, query) {
			continue
		}
		out = append(out, card)
	}
	return out
}

func documentMatches(card DocumentCard, query string) bool {
	doc := card.Document
	values := []string{
		doc.Title,
		doc.DisplayName,
		doc.OriginalFilename,
		doc.MimeType,
		string(doc.Status),
		card.OCRPreview,
		card.SearchPreview,
	}
	values = append(values, card.Tags...)
	for _, value := range values {
		if strings.Contains(strings.ToLower(value), query) {
			return true
		}
	}
	return false
}

func cardHasTag(card DocumentCard, tag string) bool {
	tag = document.NormalizeTagName(tag)
	for _, value := range card.Tags {
		if document.NormalizeTagName(value) == tag {
			return true
		}
	}
	return false
}

func (m *model) selectedCard() (DocumentCard, bool) {
	for _, card := range m.snapshot.Documents {
		if card.Document.ID == m.selected {
			return card, true
		}
	}
	return DocumentCard{}, false
}

func edgeVisible(edge document.GraphEdge, visible map[int64]bool) bool {
	return visible[edge.FromDocumentID] && visible[edge.ToDocumentID]
}

func (m *model) setCardPosition(documentID int64, x, y float64) {
	for i := range m.snapshot.Documents {
		card := &m.snapshot.Documents[i]
		if card.Document.ID != documentID {
			continue
		}
		card.Node = document.BoardNode{
			BoardName:  defaultBoardName,
			DocumentID: documentID,
			X:          x,
			Y:          y,
			Pinned:     true,
		}
		return
	}
}

func (m *model) clearFilters() {
	m.search.SetText("")
	m.filterTag = ""
	m.board.ShowAllEdges = false
	m.board.Layout = layoutFree
	m.commandHelp = false
	m.ensureSelection()
}

func (m *model) hasLiveWork() bool {
	for _, job := range m.snapshot.Jobs {
		if job.Status == jobs.StatusQueued || job.Status == jobs.StatusRunning {
			return true
		}
	}
	for _, card := range m.snapshot.Documents {
		if card.Document.Status == document.StatusProcessing {
			return true
		}
	}
	return false
}
