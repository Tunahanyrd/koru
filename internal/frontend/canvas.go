package frontend

import (
	"image"
	"math"
	"sort"
	"strings"
	"unicode"

	"koru/internal/document"
)

const (
	cardWidth          = 236
	cardHeight         = 142
	gridGap            = 272
	denseEdgeThreshold = 40
)

type layoutMode string

const (
	layoutFree    layoutMode = "free"
	layoutInbox   layoutMode = "inbox"
	layoutCluster layoutMode = "cluster"
	layoutRadial  layoutMode = "radial"
	layoutAuto    layoutMode = "auto"
)

type canvasNode struct {
	Card DocumentCard
	Rect image.Rectangle
}

type hitbox struct {
	DocumentID int64
	Rect       image.Rectangle
}

type dragState struct {
	Active      bool
	DocumentID  int64
	PointerID   uint16
	StartScreen image.Point
	LastScreen  image.Point
	StartX      float64
	StartY      float64
	Moved       bool
}

func layoutCanvasNodes(cards []DocumentCard) []canvasNode {
	return layoutCanvasNodesFor(cards, document.Graph{}, 0, layoutFree)
}

func layoutCanvasNodesFor(cards []DocumentCard, graph document.Graph, selected int64, mode layoutMode) []canvasNode {
	switch mode {
	case layoutInbox:
		return layoutInboxNodes(cards)
	case layoutCluster:
		return layoutClusterNodes(cards)
	case layoutRadial:
		return layoutRadialNodes(cards, graph, selected)
	case layoutAuto:
		return layoutAutoNodes(cards, graph, selected)
	default:
		return layoutFreeNodes(cards)
	}
}

func layoutFreeNodes(cards []DocumentCard) []canvasNode {
	nodes := make([]canvasNode, 0, len(cards))
	for index, card := range cards {
		x, y := documentPosition(card, index)
		rect := image.Rect(int(x), int(y), int(x)+cardWidth, int(y)+cardHeight)
		nodes = append(nodes, canvasNode{
			Card: card,
			Rect: rect,
		})
	}
	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].Card.Document.ID < nodes[j].Card.Document.ID
	})
	return nodes
}

func layoutInboxNodes(cards []DocumentCard) []canvasNode {
	ordered := append([]DocumentCard(nil), cards...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if !ordered[i].Document.ImportedAt.Equal(ordered[j].Document.ImportedAt) {
			return ordered[i].Document.ImportedAt.After(ordered[j].Document.ImportedAt)
		}
		return ordered[i].Document.ID > ordered[j].Document.ID
	})
	return gridNodes(ordered, 80, 90, 4)
}

func layoutClusterNodes(cards []DocumentCard) []canvasNode {
	ordered := append([]DocumentCard(nil), cards...)
	sort.SliceStable(ordered, func(i, j int) bool {
		ci := clusterName(ordered[i])
		cj := clusterName(ordered[j])
		if ci != cj {
			return ci < cj
		}
		return ordered[i].Document.ID < ordered[j].Document.ID
	})

	nodes := make([]canvasNode, 0, len(ordered))
	groupIndex := -1
	var current string
	itemIndex := 0
	for _, card := range ordered {
		group := clusterName(card)
		if group != current {
			current = group
			groupIndex++
			itemIndex = 0
		}
		col := itemIndex % 3
		row := itemIndex / 3
		x := 80 + groupIndex*720 + col*gridGap
		y := 120 + row*170
		nodes = append(nodes, canvasNode{
			Card: card,
			Rect: image.Rect(x, y, x+cardWidth, y+cardHeight),
		})
		itemIndex++
	}
	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].Card.Document.ID < nodes[j].Card.Document.ID
	})
	return nodes
}

func layoutRadialNodes(cards []DocumentCard, graph document.Graph, selected int64) []canvasNode {
	if selected == 0 && len(cards) > 0 {
		selected = cards[0].Document.ID
	}

	byID := make(map[int64]DocumentCard, len(cards))
	for _, card := range cards {
		byID[card.Document.ID] = card
	}
	selectedCard, ok := byID[selected]
	if !ok {
		return layoutFreeNodes(cards)
	}

	neighbors := graphNeighbors(graph, selected)
	neighborCards := make([]DocumentCard, 0, len(neighbors))
	used := map[int64]bool{selected: true}
	for _, id := range neighbors {
		card, ok := byID[id]
		if ok {
			neighborCards = append(neighborCards, card)
			used[id] = true
		}
	}
	sort.Slice(neighborCards, func(i, j int) bool {
		return neighborCards[i].Document.ID < neighborCards[j].Document.ID
	})

	nodes := []canvasNode{{
		Card: selectedCard,
		Rect: image.Rect(420, 260, 420+cardWidth, 260+cardHeight),
	}}
	radius := 270.0
	center := image.Pt(420+cardWidth/2, 260+cardHeight/2)
	for i, card := range neighborCards {
		angle := (2 * math.Pi * float64(i)) / math.Max(1, float64(len(neighborCards)))
		x := center.X + int(math.Cos(angle)*radius) - cardWidth/2
		y := center.Y + int(math.Sin(angle)*radius) - cardHeight/2
		nodes = append(nodes, canvasNode{Card: card, Rect: image.Rect(x, y, x+cardWidth, y+cardHeight)})
	}

	remaining := make([]DocumentCard, 0, len(cards)-len(used))
	for _, card := range cards {
		if !used[card.Document.ID] {
			remaining = append(remaining, card)
		}
	}
	sort.Slice(remaining, func(i, j int) bool {
		return remaining[i].Document.ID < remaining[j].Document.ID
	})
	nodes = append(nodes, gridNodes(remaining, 80, 680, 5)...)
	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].Card.Document.ID < nodes[j].Card.Document.ID
	})
	return nodes
}

func layoutAutoNodes(cards []DocumentCard, graph document.Graph, selected int64) []canvasNode {
	if len(cards) == 0 {
		return nil
	}
	if len(cards) == 1 {
		card := cards[0]
		return []canvasNode{{Card: card, Rect: image.Rect(420, 260, 420+cardWidth, 260+cardHeight)}}
	}

	ordered := append([]DocumentCard(nil), cards...)
	sort.SliceStable(ordered, func(i, j int) bool {
		return ordered[i].Document.ID < ordered[j].Document.ID
	})

	vectors := make(map[int64]weightedVector, len(ordered))
	for _, card := range ordered {
		vectors[card.Document.ID] = documentVector(card)
	}
	similarity := make(map[int64]map[int64]float64, len(ordered))
	for i := range ordered {
		leftID := ordered[i].Document.ID
		if similarity[leftID] == nil {
			similarity[leftID] = map[int64]float64{}
		}
		for j := i + 1; j < len(ordered); j++ {
			rightID := ordered[j].Document.ID
			score := cosineSimilarity(vectors[leftID], vectors[rightID]) + graphAffinity(graph, leftID, rightID)
			if score > 1 {
				score = 1
			}
			if similarity[rightID] == nil {
				similarity[rightID] = map[int64]float64{}
			}
			similarity[leftID][rightID] = score
			similarity[rightID][leftID] = score
		}
	}

	rootIndex := autoRootIndex(ordered, similarity, selected)
	root := ordered[rootIndex]
	remaining := append([]DocumentCard(nil), ordered[:rootIndex]...)
	remaining = append(remaining, ordered[rootIndex+1:]...)
	sort.SliceStable(remaining, func(i, j int) bool {
		ai := averageSimilarity(remaining[i].Document.ID, similarity)
		aj := averageSimilarity(remaining[j].Document.ID, similarity)
		if ai != aj {
			return ai > aj
		}
		return remaining[i].Document.ID < remaining[j].Document.ID
	})

	nodes := []canvasNode{{Card: root, Rect: image.Rect(420, 260, 420+cardWidth, 260+cardHeight)}}
	for _, card := range remaining {
		nodes = append(nodes, placeAutoNode(card, nodes, similarity))
	}
	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].Card.Document.ID < nodes[j].Card.Document.ID
	})
	return nodes
}

type weightedVector map[string]float64

func documentVector(card DocumentCard) weightedVector {
	vector := weightedVector{}
	addWeightedTokens(vector, "name:", card.Document.DisplayName, 3.0)
	addWeightedTokens(vector, "title:", card.Document.Title, 2.5)
	addWeightedTokens(vector, "ocr:", card.OCRPreview, 0.8)
	addWeightedTokens(vector, "search:", card.SearchPreview, 0.6)
	if card.Document.Extension != "" {
		vector["ext:"+strings.ToLower(strings.TrimPrefix(card.Document.Extension, "."))] += 2.5
	}
	mime := strings.ToLower(card.Document.MimeType)
	if mime != "" {
		vector["mime:"+mime] += 2.2
		if slash := strings.IndexByte(mime, '/'); slash > 0 {
			vector["mimefamily:"+mime[:slash]] += 1.4
		}
	}
	for _, tag := range card.Tags {
		tag = strings.ToLower(strings.TrimSpace(tag))
		if tag != "" {
			vector["tag:"+tag] += 5.0
		}
	}
	return vector
}

func addWeightedTokens(vector weightedVector, prefix, text string, weight float64) {
	for _, token := range tokenizeSimilarityText(text) {
		vector[prefix+token] += weight
	}
}

func tokenizeSimilarityText(text string) []string {
	fields := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	out := make([]string, 0, len(fields))
	seen := map[string]bool{}
	for _, field := range fields {
		field = strings.TrimSpace(field)
		if len([]rune(field)) < 2 || seen[field] {
			continue
		}
		seen[field] = true
		out = append(out, field)
		if len(out) == 80 {
			break
		}
	}
	return out
}

func cosineSimilarity(a, b weightedVector) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	var dot, normA, normB float64
	for key, av := range a {
		normA += av * av
		if bv := b[key]; bv != 0 {
			dot += av * bv
		}
	}
	for _, bv := range b {
		normB += bv * bv
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / math.Sqrt(normA*normB)
}

func graphAffinity(graph document.Graph, left, right int64) float64 {
	for _, edge := range graph.Edges {
		if edge.FromDocumentID == left && edge.ToDocumentID == right || edge.FromDocumentID == right && edge.ToDocumentID == left {
			switch edge.Kind {
			case document.GraphEdgeManual:
				return 0.28
			case document.GraphEdgeSharedTag:
				return 0.18
			case document.GraphEdgeSemantic:
				return 0.22
			default:
				return 0.12
			}
		}
	}
	return 0
}

func autoRootIndex(cards []DocumentCard, similarity map[int64]map[int64]float64, selected int64) int {
	if selected != 0 {
		for index, card := range cards {
			if card.Document.ID == selected {
				return index
			}
		}
	}
	bestIndex := 0
	bestScore := -1.0
	for index, card := range cards {
		score := averageSimilarity(card.Document.ID, similarity)
		if score > bestScore || score == bestScore && card.Document.ID < cards[bestIndex].Document.ID {
			bestIndex = index
			bestScore = score
		}
	}
	return bestIndex
}

func averageSimilarity(id int64, similarity map[int64]map[int64]float64) float64 {
	neighbors := similarity[id]
	if len(neighbors) == 0 {
		return 0
	}
	var total float64
	for _, score := range neighbors {
		total += score
	}
	return total / float64(len(neighbors))
}

func placeAutoNode(card DocumentCard, placed []canvasNode, similarity map[int64]map[int64]float64) canvasNode {
	anchor := placed[0]
	anchorScore := -1.0
	for _, node := range placed {
		score := similarityScore(similarity, card.Document.ID, node.Card.Document.ID)
		if score > anchorScore || score == anchorScore && node.Card.Document.ID < anchor.Card.Document.ID {
			anchor = node
			anchorScore = score
		}
	}
	anchorCenter := rectCenter(anchor.Rect)
	bestRect := image.Rect(80, 90, 80+cardWidth, 90+cardHeight)
	bestScore := math.MaxFloat64
	for ring := 0; ring < 3; ring++ {
		radius := desiredAutoDistance(anchorScore) + float64(ring-1)*80
		if radius < 190 {
			radius = 190
		}
		for step := 0; step < 24; step++ {
			angle := autoAngle(card.Document.ID, step, ring)
			x := anchorCenter.X + int(math.Cos(angle)*radius) - cardWidth/2
			y := anchorCenter.Y + int(math.Sin(angle)*radius) - cardHeight/2
			rect := image.Rect(x, y, x+cardWidth, y+cardHeight)
			score := autoPlacementStress(card.Document.ID, rect, placed, similarity)
			if score < bestScore {
				bestScore = score
				bestRect = rect
			}
		}
	}
	return canvasNode{Card: card, Rect: bestRect}
}

func desiredAutoDistance(similarity float64) float64 {
	if similarity < 0 {
		similarity = 0
	}
	if similarity > 1 {
		similarity = 1
	}
	return 220 + (1-similarity)*520
}

func autoPlacementStress(id int64, rect image.Rectangle, placed []canvasNode, similarity map[int64]map[int64]float64) float64 {
	center := rectCenter(rect)
	stress := 0.0
	for _, node := range placed {
		other := rectCenter(node.Rect)
		dx := float64(center.X - other.X)
		dy := float64(center.Y - other.Y)
		distance := math.Sqrt(dx*dx + dy*dy)
		target := desiredAutoDistance(similarityScore(similarity, id, node.Card.Document.ID))
		stress += math.Abs(distance-target) * (1 + similarityScore(similarity, id, node.Card.Document.ID)*2)
		if rectsOverlap(rect, node.Rect.Inset(-30)) {
			stress += 10000
		}
	}
	if rect.Min.X < 0 {
		stress += float64(-rect.Min.X) * 4
	}
	if rect.Min.Y < 0 {
		stress += float64(-rect.Min.Y) * 4
	}
	return stress
}

func similarityScore(similarity map[int64]map[int64]float64, left, right int64) float64 {
	if similarity[left] == nil {
		return 0
	}
	return similarity[left][right]
}

func autoAngle(id int64, step, ring int) float64 {
	const goldenAngle = 2.399963229728653
	return float64(step)*math.Pi/12 + float64(id%17)*goldenAngle + float64(ring)*0.37
}

func rectCenter(rect image.Rectangle) image.Point {
	return image.Pt(rect.Min.X+rect.Dx()/2, rect.Min.Y+rect.Dy()/2)
}

func rectsOverlap(a, b image.Rectangle) bool {
	return a.Min.X < b.Max.X && b.Min.X < a.Max.X && a.Min.Y < b.Max.Y && b.Min.Y < a.Max.Y
}

func gridNodes(cards []DocumentCard, startX, startY, cols int) []canvasNode {
	nodes := make([]canvasNode, 0, len(cards))
	if cols <= 0 {
		cols = 4
	}
	for index, card := range cards {
		col := index % cols
		row := index / cols
		x := startX + col*gridGap
		y := startY + row*170
		nodes = append(nodes, canvasNode{
			Card: card,
			Rect: image.Rect(x, y, x+cardWidth, y+cardHeight),
		})
	}
	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].Card.Document.ID < nodes[j].Card.Document.ID
	})
	return nodes
}

func documentPosition(card DocumentCard, index int) (float64, float64) {
	if card.Node.DocumentID == card.Document.ID {
		return card.Node.X, card.Node.Y
	}
	col := index % 4
	row := index / 4
	idOffset := int(card.Document.ID % 3)
	return float64(80 + col*gridGap + idOffset*14), float64(90 + row*170 + idOffset*9)
}

func clusterName(card DocumentCard) string {
	if len(card.Tags) == 0 {
		return "untagged"
	}
	tags := append([]string(nil), card.Tags...)
	sort.Strings(tags)
	return strings.ToLower(tags[0])
}

func graphNeighbors(graph document.Graph, selected int64) []int64 {
	set := make(map[int64]bool)
	for _, edge := range graph.Edges {
		switch selected {
		case edge.FromDocumentID:
			set[edge.ToDocumentID] = true
		case edge.ToDocumentID:
			set[edge.FromDocumentID] = true
		}
	}
	out := make([]int64, 0, len(set))
	for id := range set {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func nodeCenters(nodes []canvasNode) map[int64]image.Point {
	out := make(map[int64]image.Point, len(nodes))
	for _, node := range nodes {
		out[node.Card.Document.ID] = image.Pt(
			node.Rect.Min.X+node.Rect.Dx()/2,
			node.Rect.Min.Y+node.Rect.Dy()/2,
		)
	}
	return out
}

func nearestNode(nodes []canvasNode, p image.Point) (int64, bool) {
	var (
		bestID int64
		best   = math.MaxFloat64
	)
	for _, node := range nodes {
		center := image.Pt(node.Rect.Min.X+node.Rect.Dx()/2, node.Rect.Min.Y+node.Rect.Dy()/2)
		dx := float64(center.X - p.X)
		dy := float64(center.Y - p.Y)
		dist := dx*dx + dy*dy
		if dist < best {
			best = dist
			bestID = node.Card.Document.ID
		}
	}
	return bestID, bestID != 0
}

func nearbyNode(nodes []canvasNode, selected int64, dx, dy int) (int64, bool) {
	centers := nodeCenters(nodes)
	current, ok := centers[selected]
	if !ok {
		return nearestNode(nodes, image.Pt(0, 0))
	}

	var (
		bestID int64
		best   = math.MaxFloat64
	)
	for id, center := range centers {
		if id == selected {
			continue
		}
		vx := center.X - current.X
		vy := center.Y - current.Y
		if dx < 0 && vx >= 0 || dx > 0 && vx <= 0 || dy < 0 && vy >= 0 || dy > 0 && vy <= 0 {
			continue
		}
		primary := math.Abs(float64(vx*dx + vy*dy))
		cross := math.Abs(float64(vx*dy - vy*dx))
		dist := primary + cross*2
		if dist < best {
			best = dist
			bestID = id
		}
	}
	return bestID, bestID != 0
}

func hitboxesFromNodes(nodes []canvasNode) []hitbox {
	boxes := make([]hitbox, 0, len(nodes))
	for _, node := range nodes {
		boxes = append(boxes, hitbox{
			DocumentID: node.Card.Document.ID,
			Rect:       node.Rect,
		})
	}
	return boxes
}

func hitboxAt(boxes []hitbox, p image.Point) (int64, bool) {
	for i := len(boxes) - 1; i >= 0; i-- {
		if p.In(boxes[i].Rect) {
			return boxes[i].DocumentID, true
		}
	}
	return 0, false
}

func startDrag(documentID int64, pointerID uint16, screen image.Point, startX, startY float64) dragState {
	return dragState{
		Active:      true,
		DocumentID:  documentID,
		PointerID:   pointerID,
		StartScreen: screen,
		LastScreen:  screen,
		StartX:      startX,
		StartY:      startY,
	}
}

func updateDrag(drag dragState, screen image.Point, zoom float32) (dragState, float64, float64) {
	if zoom <= 0 {
		zoom = 1
	}
	dx := float64(screen.X-drag.StartScreen.X) / float64(zoom)
	dy := float64(screen.Y-drag.StartScreen.Y) / float64(zoom)
	if math.Abs(dx) > 1 || math.Abs(dy) > 1 {
		drag.Moved = true
	}
	drag.LastScreen = screen
	return drag, drag.StartX + dx, drag.StartY + dy
}

func finishDrag(drag dragState) (int64, bool) {
	return drag.DocumentID, drag.Active && drag.Moved
}

func visibleDocumentSet(cards []DocumentCard) map[int64]bool {
	out := make(map[int64]bool, len(cards))
	for _, card := range cards {
		out[card.Document.ID] = true
	}
	return out
}

func countVisibleEdges(graph document.Graph, visible map[int64]bool) int {
	count := 0
	for _, edge := range graph.Edges {
		if edgeVisible(edge, visible) {
			count++
		}
	}
	return count
}

func visibleGraphEdges(graph document.Graph, visible map[int64]bool, selected int64, showAll bool) []document.GraphEdge {
	filterSelected := !showAll && selected > 0
	out := make([]document.GraphEdge, 0, len(graph.Edges))
	for _, edge := range graph.Edges {
		if !edgeVisible(edge, visible) {
			continue
		}
		if filterSelected && edge.FromDocumentID != selected && edge.ToDocumentID != selected {
			continue
		}
		out = append(out, edge)
	}
	return out
}
