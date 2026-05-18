package tags

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"koru/internal/document"
	"koru/internal/store"
)

type Repository struct {
	db *sql.DB
}

var _ document.TagRepository = (*Repository)(nil)

var ErrMissingTagDB = errors.New("tag repository db is nil")

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateTag(ctx context.Context, name string) (document.Tag, error) {
	if err := r.validate(); err != nil {
		return document.Tag{}, err
	}

	now := time.Now().UTC()
	return scanTag(r.db.QueryRowContext(ctx, insertTagSQL, name, store.FormatDBTime(now)))
}

func (r *Repository) GetTagByName(ctx context.Context, name string) (document.Tag, error) {
	if err := r.validate(); err != nil {
		return document.Tag{}, err
	}

	return scanTag(r.db.QueryRowContext(ctx, selectTagByNameSQL, name))
}

func (r *Repository) GetOrCreateTag(ctx context.Context, name string) (document.Tag, error) {
	tag, err := r.GetTagByName(ctx, name)
	if err == nil {
		return tag, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return document.Tag{}, err
	}

	return r.CreateTag(ctx, name)
}

func (r *Repository) ListTags(ctx context.Context) ([]document.Tag, error) {
	if err := r.validate(); err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, listTagsSQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []document.Tag
	for rows.Next() {
		tag, err := scanTag(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, tag)
	}
	return out, rows.Err()
}

func (r *Repository) AddDocumentTag(ctx context.Context, documentID int64, tagName string) error {
	if err := r.validate(); err != nil {
		return err
	}

	tag, err := r.GetOrCreateTag(ctx, tagName)
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, insertDocumentTagSQL, documentID, tag.ID)
	return err
}

func (r *Repository) RemoveDocumentTag(ctx context.Context, documentID int64, tagName string) error {
	if err := r.validate(); err != nil {
		return err
	}

	tag, err := r.GetTagByName(ctx, tagName)
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, deleteDocumentTagSQL, documentID, tag.ID)
	return err
}

func (r *Repository) ListDocumentTags(ctx context.Context, documentID int64) ([]document.Tag, error) {
	if err := r.validate(); err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, listDocumentTagsSQL, documentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []document.Tag
	for rows.Next() {
		tag, err := scanTag(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, tag)
	}
	return out, rows.Err()
}

func (r *Repository) validate() error {
	if r == nil || r.db == nil {
		return ErrMissingTagDB
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanTag(row scanner) (document.Tag, error) {
	var (
		tag       document.Tag
		createdAt string
	)

	if err := row.Scan(&tag.ID, &tag.Name, &createdAt); err != nil {
		return document.Tag{}, err
	}

	parsed, err := store.ParseDBTime(createdAt)
	if err != nil {
		return document.Tag{}, fmt.Errorf("parse tag created_at: %w", err)
	}
	tag.CreatedAt = parsed

	return tag, nil
}
