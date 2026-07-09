package frontend

import (
	"image"
	"testing"
	"time"

	"koru/internal/document"

	"gioui.org/layout"
	"gioui.org/unit"
)

func TestLayoutCanvasNodesUsesPersistedPosition(t *testing.T) {
	cards := []DocumentCard{
		{
			Document: document.Document{ID: 7, DisplayName: "contract.pdf"},
			Node: document.BoardNode{
				BoardName:  defaultBoardName,
				DocumentID: 7,
				X:          320,
				Y:          180,
			},
		},
	}

	nodes := layoutCanvasNodes(cards)
	if len(nodes) != 1 {
		t.Fatalf("nodes = %d, want 1", len(nodes))
	}
	if nodes[0].Rect.Min.X != 320 || nodes[0].Rect.Min.Y != 180 {
		t.Fatalf("node position = %v, want 320,180", nodes[0].Rect.Min)
	}
}

func TestLayoutCanvasNodesFallbackIsDeterministic(t *testing.T) {
	cards := []DocumentCard{
		{Document: document.Document{ID: 1, DisplayName: "a.txt"}},
		{Document: document.Document{ID: 2, DisplayName: "b.txt"}},
	}

	first := layoutCanvasNodes(cards)
	second := layoutCanvasNodes(cards)
	if len(first) != len(second) {
		t.Fatalf("node lengths differ")
	}
	for i := range first {
		if first[i].Rect != second[i].Rect {
			t.Fatalf("fallback layout drifted: %v != %v", first[i].Rect, second[i].Rect)
		}
	}
}

func TestLayoutCanvasNodesUsesFixedCardRect(t *testing.T) {
	cards := []DocumentCard{{Document: document.Document{ID: 1, DisplayName: "a.txt"}}}
	nodes := layoutCanvasNodesFor(cards, document.Graph{}, 0, layoutFree)
	if len(nodes) != 1 {
		t.Fatalf("nodes = %d, want 1", len(nodes))
	}
	if nodes[0].Rect.Dx() != cardWidth || nodes[0].Rect.Dy() != cardHeight {
		t.Fatalf("rect = %v, want fixed size %dx%d", nodes[0].Rect, cardWidth, cardHeight)
	}
}

func TestUIDimensionsIncludeDeviceAndUserScale(t *testing.T) {
	m := &model{uiScale: 1.25, deviceDPScale: 2}
	if got := m.ui(10); got != 25 {
		t.Fatalf("ui size = %d, want 25", got)
	}
}

func TestBoardContentContextUsesLogicalBoardUnits(t *testing.T) {
	m := &model{uiScale: 1.25, deviceDPScale: 2, deviceSPScale: 3}
	gtx := layout.Context{Metric: unit.Metric{PxPerDp: 2.5, PxPerSp: 3.75}}

	got := m.boardContentContext(gtx)
	if got.Metric.PxPerDp != 1 || got.Metric.PxPerSp != 1 {
		t.Fatalf("metric = %.2f/%.2f, want 1.00/1.00", got.Metric.PxPerDp, got.Metric.PxPerSp)
	}
}

func TestBoardScreenScaleUsesDeviceScale(t *testing.T) {
	m := &model{deviceDPScale: 2, board: boardState{Zoom: 1.5}}
	if got := m.boardScreenScaleValue(); got != 3 {
		t.Fatalf("board screen scale = %.2f, want 3.00", got)
	}
}

func TestBoardCoordinatesRespectCanvasOrigin(t *testing.T) {
	m := &model{
		deviceDPScale: 1,
		canvasRect:    image.Rect(20, 30, 520, 430),
		board: boardState{
			ViewportX: 100,
			ViewportY: 200,
			Zoom:      2,
		},
	}

	screen := m.boardToScreen(image.Pt(130, 240))
	if screen != (image.Point{X: 80, Y: 110}) {
		t.Fatalf("screen point = %v, want 80,110", screen)
	}
	board := m.screenToBoard(screen)
	if board != (image.Point{X: 130, Y: 240}) {
		t.Fatalf("board point = %v, want 130,240", board)
	}
}

func TestBoardInputAreasExcludeFloatingControls(t *testing.T) {
	rect := image.Rect(0, 0, 500, 400)
	controls := image.Rect(320, 300, 480, 360)
	areas := boardInputAreas(rect, controls)
	if len(areas) != 4 {
		t.Fatalf("areas = %d, want 4", len(areas))
	}
	for _, area := range areas {
		if area.Overlaps(controls) {
			t.Fatalf("input area %v overlaps controls %v", area, controls)
		}
	}
}

func TestBoardPointerInsideExcludesControls(t *testing.T) {
	m := &model{
		canvasRect:       image.Rect(0, 0, 500, 400),
		boardControlRect: image.Rect(320, 300, 480, 360),
	}
	if !m.boardPointerInside(image.Pt(30, 40)) {
		t.Fatal("canvas point should be accepted")
	}
	if m.boardPointerInside(image.Pt(340, 320)) {
		t.Fatal("control point should be rejected")
	}
	if m.boardPointerInside(image.Pt(520, 10)) {
		t.Fatal("outside point should be rejected")
	}
}

func TestLayoutModes(t *testing.T) {
	now := time.Now()
	cards := []DocumentCard{
		{Document: document.Document{ID: 1, DisplayName: "b.txt", ImportedAt: now.Add(-time.Hour)}, Tags: []string{"beta"}},
		{Document: document.Document{ID: 2, DisplayName: "a.txt", ImportedAt: now}, Tags: []string{"alpha"}},
		{Document: document.Document{ID: 3, DisplayName: "none.txt", ImportedAt: now.Add(-2 * time.Hour)}},
	}

	cluster := layoutCanvasNodesFor(cards, document.Graph{}, 0, layoutCluster)
	clusterPos := positionsByID(cluster)
	if clusterPos[2].X != 80 {
		t.Fatalf("alpha group x = %d, want 80", clusterPos[2].X)
	}
	if clusterPos[1].X <= clusterPos[2].X {
		t.Fatalf("beta group x = %d, want after alpha x %d", clusterPos[1].X, clusterPos[2].X)
	}

	inbox := layoutCanvasNodesFor(cards, document.Graph{}, 0, layoutInbox)
	inboxPos := positionsByID(inbox)
	if inboxPos[2] != (point{80, 90}) {
		t.Fatalf("newest inbox position = %+v, want 80,90", inboxPos[2])
	}
}

func TestRadialLayoutCentersSelectedAndPlacesNeighbors(t *testing.T) {
	cards := []DocumentCard{
		{Document: document.Document{ID: 1, DisplayName: "center.txt"}},
		{Document: document.Document{ID: 2, DisplayName: "neighbor.txt"}},
		{Document: document.Document{ID: 3, DisplayName: "other.txt"}},
	}
	graph := document.Graph{Edges: []document.GraphEdge{{
		FromDocumentID: 1,
		ToDocumentID:   2,
		Kind:           document.GraphEdgeManual,
	}}}

	nodes := layoutCanvasNodesFor(cards, graph, 1, layoutRadial)
	pos := positionsByID(nodes)
	if pos[1] != (point{420, 260}) {
		t.Fatalf("selected position = %+v, want 420,260", pos[1])
	}
	if pos[2] == pos[1] {
		t.Fatalf("neighbor should not overlap selected node")
	}
}

func TestAutoLayoutPlacesSimilarDocumentsCloser(t *testing.T) {
	cards := []DocumentCard{
		{
			Document:   document.Document{ID: 1, DisplayName: "invoice-july.pdf", MimeType: "application/pdf", Extension: ".pdf"},
			Tags:       []string{"finance"},
			OCRPreview: "invoice vendor payment total july",
		},
		{
			Document:   document.Document{ID: 2, DisplayName: "invoice-august.pdf", MimeType: "application/pdf", Extension: ".pdf"},
			Tags:       []string{"finance"},
			OCRPreview: "invoice vendor payment total august",
		},
		{
			Document:      document.Document{ID: 3, DisplayName: "terminal-photo.jpg", MimeType: "image/jpeg", Extension: ".jpg"},
			SearchPreview: "photo terminal glare desktop",
		},
	}

	nodes := layoutCanvasNodesFor(cards, document.Graph{}, 1, layoutAuto)
	centers := nodeCenters(nodes)
	similarDistance := squaredDistance(centers[1], centers[2])
	unrelatedDistance := squaredDistance(centers[1], centers[3])
	if similarDistance >= unrelatedDistance {
		t.Fatalf("auto layout distances similar=%d unrelated=%d, want similar closer", similarDistance, unrelatedDistance)
	}
}

func TestHitboxAtUsesTopmostNode(t *testing.T) {
	boxes := []hitbox{
		{DocumentID: 1, Rect: imageRect(0, 0, 100, 100)},
		{DocumentID: 2, Rect: imageRect(50, 50, 150, 150)},
	}
	got, ok := hitboxAt(boxes, imagePoint(60, 60))
	if !ok || got != 2 {
		t.Fatalf("hitbox = %d,%v want 2,true", got, ok)
	}
}

func TestDragStateUpdatesAndFinishesOnlyWhenMoved(t *testing.T) {
	drag := startDrag(7, 3, imagePoint(10, 10), 100, 200)
	docID, moved := finishDrag(drag)
	if docID != 7 || moved {
		t.Fatalf("finish before move = %d,%v want 7,false", docID, moved)
	}

	drag, x, y := updateDrag(drag, imagePoint(30, 50), 2)
	if x != 110 || y != 220 {
		t.Fatalf("updated position = %.0f,%.0f want 110,220", x, y)
	}
	docID, moved = finishDrag(drag)
	if docID != 7 || !moved {
		t.Fatalf("finish after move = %d,%v want 7,true", docID, moved)
	}
}

func TestVisibleGraphEdgesFiltersToSelectionUnlessShowAll(t *testing.T) {
	smallVisible := map[int64]bool{1: true, 2: true, 3: true}
	smallGraph := document.Graph{Edges: []document.GraphEdge{
		{FromDocumentID: 1, ToDocumentID: 2, Kind: document.GraphEdgeSharedTag},
		{FromDocumentID: 2, ToDocumentID: 3, Kind: document.GraphEdgeSharedTag},
	}}
	selectedOnly := visibleGraphEdges(smallGraph, smallVisible, 1, false)
	if len(selectedOnly) != 1 || selectedOnly[0].FromDocumentID != 1 {
		t.Fatalf("small selected edges = %+v, want only edge from selected document", selectedOnly)
	}

	visible := map[int64]bool{}
	graph := document.Graph{}
	for i := int64(1); i <= denseEdgeThreshold+2; i++ {
		visible[i] = true
		graph.Edges = append(graph.Edges, document.GraphEdge{
			FromDocumentID: i,
			ToDocumentID:   i + 1,
			Kind:           document.GraphEdgeSharedTag,
		})
		visible[i+1] = true
	}

	got := visibleGraphEdges(graph, visible, 1, false)
	if len(got) != 1 {
		t.Fatalf("selected edges = %d, want 1", len(got))
	}
	all := visibleGraphEdges(graph, visible, 1, true)
	if len(all) != len(graph.Edges) {
		t.Fatalf("all dense edges = %d, want %d", len(all), len(graph.Edges))
	}
	if edgePatternFor(document.GraphEdgeSharedTag) != edgeDashed {
		t.Fatalf("shared tag edge should be dashed")
	}
	if edgePatternFor(document.GraphEdgeSemantic) != edgeDotted {
		t.Fatalf("semantic edge should be dotted")
	}
}

type point struct {
	X int
	Y int
}

func positionsByID(nodes []canvasNode) map[int64]point {
	out := make(map[int64]point, len(nodes))
	for _, node := range nodes {
		out[node.Card.Document.ID] = point{node.Rect.Min.X, node.Rect.Min.Y}
	}
	return out
}

func imagePoint(x, y int) image.Point {
	return image.Pt(x, y)
}

func imageRect(x0, y0, x1, y1 int) image.Rectangle {
	return image.Rect(x0, y0, x1, y1)
}

func squaredDistance(a, b image.Point) int {
	dx := a.X - b.X
	dy := a.Y - b.Y
	return dx*dx + dy*dy
}
