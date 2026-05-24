package document

type GraphEdgeKind string

const (
	GraphEdgeSharedTag GraphEdgeKind = "shared_tag"
	GraphEdgeManual    GraphEdgeKind = "manual"
	GraphEdgeSemantic  GraphEdgeKind = "semantic"
)

type Graph struct {
	Nodes []GraphNode `json:"nodes"`
	Edges []GraphEdge `json:"edges"`
}

type GraphNode struct {
	Document Document `json:"document"`
	Tags     []string `json:"tags,omitempty"`
	X        float64  `json:"x"`
	Y        float64  `json:"y"`
	Pinned   bool     `json:"pinned"`
}

type GraphEdge struct {
	FromDocumentID int64         `json:"from_document_id"`
	ToDocumentID   int64         `json:"to_document_id"`
	Kind           GraphEdgeKind `json:"kind"`
	Reasons        []string      `json:"reasons,omitempty"`
}

