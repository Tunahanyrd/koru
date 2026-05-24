package app

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"koru/internal/document"
)

func TestRunGraphJSONTracksSharedTagsAcrossTrashLifecycle(t *testing.T) {
	dataDir := t.TempDir()
	fixturesDir := t.TempDir()

	files := []string{
		fileWithContent(t, fixturesDir, "alpha.txt", "alpha invoice tax"),
		fileWithContent(t, fixturesDir, "beta.txt", "beta invoice tax"),
		fileWithContent(t, fixturesDir, "gamma.txt", "gamma tax"),
		fileWithContent(t, fixturesDir, "delta.txt", "delta unrelated"),
	}

	for _, path := range files {
		captureStdout(t, func() {
			if err := Run([]string{"import", "-data-dir", dataDir, path}); err != nil {
				t.Fatalf("import %s: %v", filepath.Base(path), err)
			}
		})
	}

	addGraphTag(t, dataDir, 1, "invoice")
	addGraphTag(t, dataDir, 1, "tax")
	addGraphTag(t, dataDir, 2, "invoice")
	addGraphTag(t, dataDir, 2, "tax")
	addGraphTag(t, dataDir, 3, "tax")
	addGraphTag(t, dataDir, 4, "unrelated")

	graph := runGraphJSON(t, dataDir)
	assertGraphShape(t, graph, 4, map[[2]int64][]string{
		{1, 2}: []string{"invoice", "tax"},
		{1, 3}: []string{"tax"},
		{2, 3}: []string{"tax"},
	})

	captureStdout(t, func() {
		if err := Run([]string{"delete", "-data-dir", dataDir, "2"}); err != nil {
			t.Fatalf("delete document 2: %v", err)
		}
	})

	graph = runGraphJSON(t, dataDir)
	assertGraphShape(t, graph, 3, map[[2]int64][]string{
		{1, 3}: []string{"tax"},
	})

	captureStdout(t, func() {
		if err := Run([]string{"restore", "-data-dir", dataDir, "2"}); err != nil {
			t.Fatalf("restore document 2: %v", err)
		}
	})

	graph = runGraphJSON(t, dataDir)
	assertGraphShape(t, graph, 4, map[[2]int64][]string{
		{1, 2}: []string{"invoice", "tax"},
		{1, 3}: []string{"tax"},
		{2, 3}: []string{"tax"},
	})
}

func addGraphTag(t *testing.T, dataDir string, documentID int64, tag string) {
	t.Helper()

	captureStdout(t, func() {
		if err := Run([]string{"tag", "add", "-data-dir", dataDir, intToString(documentID), tag}); err != nil {
			t.Fatalf("tag document %d with %s: %v", documentID, tag, err)
		}
	})
}

func runGraphJSON(t *testing.T, dataDir string) document.Graph {
	t.Helper()

	output := captureStdout(t, func() {
		if err := Run([]string{"graph", "-data-dir", dataDir, "--json"}); err != nil {
			t.Fatalf("graph json: %v", err)
		}
	})

	var graph document.Graph
	if err := json.Unmarshal([]byte(output), &graph); err != nil {
		t.Fatalf("decode graph JSON: %v\n%s", err, output)
	}
	return graph
}

func assertGraphShape(t *testing.T, graph document.Graph, wantNodes int, wantEdges map[[2]int64][]string) {
	t.Helper()

	if len(graph.Nodes) != wantNodes {
		t.Fatalf("graph nodes = %d, want %d: %+v", len(graph.Nodes), wantNodes, graph.Nodes)
	}
	if len(graph.Edges) != len(wantEdges) {
		t.Fatalf("graph edges = %+v, want %d edges", graph.Edges, len(wantEdges))
	}

	for _, edge := range graph.Edges {
		key := [2]int64{edge.FromDocumentID, edge.ToDocumentID}
		wantReasons, ok := wantEdges[key]
		if !ok {
			t.Fatalf("unexpected graph edge %+v", edge)
		}
		if !slices.Equal(edge.Reasons, wantReasons) {
			t.Fatalf("edge %v reasons = %+v, want %+v", key, edge.Reasons, wantReasons)
		}
	}
}

func intToString(v int64) string {
	return strconv.FormatInt(v, 10)
}
