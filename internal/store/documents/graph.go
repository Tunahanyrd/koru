package documents

import (
	"context"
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

	edges, err := r.listSharedTagGraphEdges(ctx)
	if err != nil {
		return document.Graph{}, err
	}

	return document.Graph{
		Nodes: nodes,
		Edges: edges,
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
			doc  document.Document
			tags string
		)
		if err := scanDocumentWithExtra(rows, &doc, &tags); err != nil {
			return nil, err
		}
		nodes = append(nodes, document.GraphNode{
			Document: doc,
			Tags:     splitGraphList(tags),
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
