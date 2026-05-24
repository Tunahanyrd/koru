package documents

import (
	"context"
	"slices"
	"strings"

	"koru/internal/document"
)

func (r *DocumentRepository) Graph(ctx context.Context) (document.Graph, error) {
	if err := r.validate(); err != nil {
		return document.Graph{}, err
	}

	nodes, err := r.listGraphNodes(ctx)
	if err != nil {
		return document.Graph{}, err
	}

	tagEdges, err := r.listSharedTagGraphEdges(ctx)
	if err != nil {
		return document.Graph{}, err
	}

	manualEdges, err := r.listManualGraphEdges(ctx)
	if err != nil {
		return document.Graph{}, err
	}

	semanticEdges := r.generateSemanticEdges(nodes)

	allEdges := append(tagEdges, manualEdges...)
	allEdges = append(allEdges, semanticEdges...)
	sortGraphEdges(allEdges)

	return document.Graph{
		Nodes: nodes,
		Edges: allEdges,
	}, nil
}

func (r *DocumentRepository) listGraphNodes(ctx context.Context) ([]document.GraphNode, error) {
	rows, err := r.db.QueryContext(ctx, listGraphNodesSQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var nodes []document.GraphNode
	for rows.Next() {
		var (
			doc    document.Document
			tags   string
			x      float64
			y      float64
			pinned int
		)
		if err := scanDocumentWithExtra(rows, &doc, &tags, &x, &y, &pinned); err != nil {
			return nil, err
		}
		nodes = append(nodes, document.GraphNode{
			Document: doc,
			Tags:     splitGraphList(tags),
			X:        x,
			Y:        y,
			Pinned:   pinned != 0,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return nodes, nil
}

func (r *DocumentRepository) listSharedTagGraphEdges(ctx context.Context) ([]document.GraphEdge, error) {
	rows, err := r.db.QueryContext(ctx, listSharedTagGraphEdgesSQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var edges []document.GraphEdge
	for rows.Next() {
		var (
			edge       document.GraphEdge
			sharedTags string
		)
		if err := rows.Scan(&edge.FromDocumentID, &edge.ToDocumentID, &sharedTags); err != nil {
			return nil, err
		}
		edge.Kind = document.GraphEdgeSharedTag
		edge.Reasons = splitGraphList(sharedTags)
		edges = append(edges, edge)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return edges, nil
}

func (r *DocumentRepository) listManualGraphEdges(ctx context.Context) ([]document.GraphEdge, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT dl.source_document_id, dl.target_document_id, COALESCE(dl.description, '')
		FROM document_links dl
		JOIN documents d1 ON d1.id = dl.source_document_id AND d1.deleted_at IS NULL
		JOIN documents d2 ON d2.id = dl.target_document_id AND d2.deleted_at IS NULL
		ORDER BY dl.source_document_id ASC, dl.target_document_id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var edges []document.GraphEdge
	for rows.Next() {
		var (
			edge document.GraphEdge
			desc string
		)
		if err := rows.Scan(&edge.FromDocumentID, &edge.ToDocumentID, &desc); err != nil {
			return nil, err
		}
		edge.Kind = document.GraphEdgeManual
		if desc != "" {
			edge.Reasons = []string{desc}
		} else {
			edge.Reasons = []string{"Manual Link"}
		}
		edges = append(edges, edge)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return edges, nil
}

func (r *DocumentRepository) generateSemanticEdges(nodes []document.GraphNode) []document.GraphEdge {
	var edges []document.GraphEdge

	for i := 0; i < len(nodes); i++ {
		for j := i + 1; j < len(nodes); j++ {
			n1 := nodes[i]
			n2 := nodes[j]

			// Simple title word overlap heuristic
			w1 := getSignificantWords(n1.Document.Title)
			w2 := getSignificantWords(n2.Document.Title)

			var overlap []string
			for word := range w1 {
				if _, exists := w2[word]; exists {
					overlap = append(overlap, word)
				}
			}
			slices.Sort(overlap)

			// If they overlap on at least one significant word, draw a semantic edge
			if len(overlap) > 0 {
				edges = append(edges, document.GraphEdge{
					FromDocumentID: n1.Document.ID,
					ToDocumentID:   n2.Document.ID,
					Kind:           document.GraphEdgeSemantic,
					Reasons:        overlap,
				})
			}
		}
	}

	return edges
}

func sortGraphEdges(edges []document.GraphEdge) {
	slices.SortFunc(edges, func(a, b document.GraphEdge) int {
		if a.FromDocumentID != b.FromDocumentID {
			if a.FromDocumentID < b.FromDocumentID {
				return -1
			}
			return 1
		}
		if a.ToDocumentID != b.ToDocumentID {
			if a.ToDocumentID < b.ToDocumentID {
				return -1
			}
			return 1
		}
		return strings.Compare(string(a.Kind), string(b.Kind))
	})
}

func getSignificantWords(title string) map[string]bool {
	words := make(map[string]bool)
	title = strings.ToLower(title)

	// Split on non-alphanumeric characters
	currentWord := strings.Builder{}
	for _, r := range title {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			currentWord.WriteRune(r)
		} else {
			if currentWord.Len() > 0 {
				addWordIfSignificant(words, currentWord.String())
				currentWord.Reset()
			}
		}
	}
	if currentWord.Len() > 0 {
		addWordIfSignificant(words, currentWord.String())
	}
	return words
}

func addWordIfSignificant(words map[string]bool, word string) {
	if len(word) < 4 {
		return
	}
	// Ignore common generic words
	switch word {
	case "copy", "draft", "final", "version", "file", "document", "docx", "pdf", "text", "invoice", "receipt":
		return
	}
	words[word] = true
}

func splitGraphList(value string) []string {
	if value == "" {
		return nil
	}

	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
