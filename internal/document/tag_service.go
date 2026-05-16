package document

import (
	"context"
	"koru/internal/apperrors"
	"strings"
)

type TagService struct {
	tagRepository TagRepository
	documents     DocumentReader
}

func NewTagService(tagRepository TagRepository, documents DocumentReader) *TagService {
	return &TagService{
		tagRepository: tagRepository,
		documents:     documents,
	}
}

func (s *TagService) CreateTag(ctx context.Context, name string) (Tag, error) {
	if err := s.validate(); err != nil {
		return Tag{}, err
	}

	name = NormalizeTagName(name)
	if name == "" {
		return Tag{}, apperrors.ErrMissingTagName
	}

	return s.tagRepository.CreateTag(ctx, name)
}

func (s *TagService) GetTagByName(ctx context.Context, name string) (Tag, error) {
	if err := s.validate(); err != nil {
		return Tag{}, err
	}

	name = NormalizeTagName(name)
	if name == "" {
		return Tag{}, apperrors.ErrMissingTagName
	}

	return s.tagRepository.GetTagByName(ctx, name)
}

func (s *TagService) GetOrCreateTag(ctx context.Context, name string) (Tag, error) {
	if err := s.validate(); err != nil {
		return Tag{}, err
	}

	name = NormalizeTagName(name)
	if name == "" {
		return Tag{}, apperrors.ErrMissingTagName
	}

	return s.tagRepository.GetOrCreateTag(ctx, name)
}

func (s *TagService) ListTags(ctx context.Context) ([]Tag, error) {
	if err := s.validate(); err != nil {
		return nil, err
	}

	return s.tagRepository.ListTags(ctx)
}

func (s *TagService) AddDocumentTag(ctx context.Context, documentID int64, tagName string) error {
	if err := s.validate(); err != nil {
		return err
	}
	if documentID <= 0 {
		return apperrors.ErrInvalidDocumentID
	}

	tagName = NormalizeTagName(tagName)
	if tagName == "" {
		return apperrors.ErrMissingTagName
	}

	if _, err := s.documents.Get(ctx, documentID); err != nil {
		return err
	}

	return s.tagRepository.AddDocumentTag(ctx, documentID, tagName)
}

func (s *TagService) RemoveDocumentTag(ctx context.Context, documentID int64, tagName string) error {
	if err := s.validate(); err != nil {
		return err
	}
	if documentID <= 0 {
		return apperrors.ErrInvalidDocumentID
	}

	tagName = NormalizeTagName(tagName)
	if tagName == "" {
		return apperrors.ErrMissingTagName
	}

	if _, err := s.documents.Get(ctx, documentID); err != nil {
		return err
	}

	return s.tagRepository.RemoveDocumentTag(ctx, documentID, tagName)
}

func (s *TagService) ListDocumentTags(ctx context.Context, documentID int64) ([]Tag, error) {
	if err := s.validate(); err != nil {
		return nil, err
	}
	if documentID <= 0 {
		return nil, apperrors.ErrInvalidDocumentID
	}

	if _, err := s.documents.Get(ctx, documentID); err != nil {
		return nil, err
	}

	return s.tagRepository.ListDocumentTags(ctx, documentID)
}

func NormalizeTagName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.TrimPrefix(name, "#")
	name = strings.ToLower(name)

	fields := strings.Fields(name)
	return strings.Join(fields, "-")
}

func (s *TagService) validate() error {
	if s == nil {
		return apperrors.ErrMissingRepository
	}
	if s.tagRepository == nil {
		return apperrors.ErrMissingRepository
	}
	if s.documents == nil {
		return apperrors.ErrMissingRepository
	}
	return nil
}
