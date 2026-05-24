package documents

import (
	"context"
	"time"

	"koru/internal/document"
	"koru/internal/store"
)

// SaveBoardNode inserts or updates the visual coordinates and pinned state of a document node.
func (r *DocumentRepository) SaveBoardNode(ctx context.Context, node document.BoardNode) error {
	if err := r.validate(); err != nil {
		return err
	}
	if node.BoardName == "" {
		node.BoardName = "main"
	}
	pinnedVal := 0
	if node.Pinned {
		pinnedVal = 1
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO board_nodes (board_name, document_id, x, y, pinned)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(board_name, document_id) DO UPDATE SET
			x = excluded.x,
			y = excluded.y,
			pinned = excluded.pinned
	`, node.BoardName, node.DocumentID, node.X, node.Y, pinnedVal)
	return err
}

// ListBoardNodes returns persisted node positions for a named board.
func (r *DocumentRepository) ListBoardNodes(ctx context.Context, boardName string) ([]document.BoardNode, error) {
	if err := r.validate(); err != nil {
		return nil, err
	}
	if boardName == "" {
		boardName = "main"
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT board_name, document_id, x, y, pinned
		FROM board_nodes
		WHERE board_name = ?
		ORDER BY document_id ASC
	`, boardName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var nodes []document.BoardNode
	for rows.Next() {
		var node document.BoardNode
		var pinned int
		if err := rows.Scan(&node.BoardName, &node.DocumentID, &node.X, &node.Y, &pinned); err != nil {
			return nil, err
		}
		node.Pinned = pinned != 0
		nodes = append(nodes, node)
	}
	return nodes, rows.Err()
}

// AddDocumentLink adds a directed connection between two documents.
func (r *DocumentRepository) AddDocumentLink(ctx context.Context, sourceID, targetID int64, description string) error {
	if err := r.validate(); err != nil {
		return err
	}
	now := store.FormatDBTime(time.Now().UTC())
	_, err := r.db.ExecContext(ctx, `
		INSERT OR IGNORE INTO document_links (source_document_id, target_document_id, description, created_at)
		VALUES (?, ?, ?, ?)
	`, sourceID, targetID, description, now)
	return err
}

// ListDocumentLinks returns user-created manual document links.
func (r *DocumentRepository) ListDocumentLinks(ctx context.Context) ([]document.DocumentLink, error) {
	if err := r.validate(); err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, source_document_id, target_document_id, COALESCE(description, ''), created_at
		FROM document_links
		ORDER BY source_document_id ASC, target_document_id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var links []document.DocumentLink
	for rows.Next() {
		var link document.DocumentLink
		if err := rows.Scan(&link.ID, &link.SourceDocumentID, &link.TargetDocumentID, &link.Description, &link.CreatedAt); err != nil {
			return nil, err
		}
		links = append(links, link)
	}
	return links, rows.Err()
}

// RemoveDocumentLink deletes any directed link between two documents in either direction.
func (r *DocumentRepository) RemoveDocumentLink(ctx context.Context, sourceID, targetID int64) error {
	if err := r.validate(); err != nil {
		return err
	}
	_, err := r.db.ExecContext(ctx, `
		DELETE FROM document_links
		WHERE (source_document_id = ? AND target_document_id = ?)
		   OR (source_document_id = ? AND target_document_id = ?)
	`, sourceID, targetID, targetID, sourceID)
	return err
}
