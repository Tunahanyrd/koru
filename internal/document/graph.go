package document

type GraphEdgeKind string

const (
	GraphEdgeSharedTag GraphEdgeKind = "shared_tag"
)

type Graph struct {
	Nodes []GraphNode `json:"nodes"`
	Edges []GraphEdge `json:"edges"`
}

type GraphNode struct {
	Document Document `json:"document"`
	Tags     []string `json:"tags,omitempty"`
}

type GraphEdge struct {
	FromDocumentID int64         `json:"from_document_id"`
	ToDocumentID   int64         `json:"to_document_id"`
	Kind           GraphEdgeKind `json:"kind"`
	Reasons        []string      `json:"reasons,omitempty"`
}
