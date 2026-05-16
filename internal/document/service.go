package document

import (
	"koru/internal/apperrors"
	"koru/internal/blob"
	"koru/internal/ocr"
	"koru/internal/search"
)

type Service struct {
	storage     *blob.Storage
	repository  Repository
	ocr         ocr.Extractor
	searchIndex search.Index
}

func NewService(storage *blob.Storage, repository Repository, extractor ocr.Extractor, searchIndex search.Index) *Service {
	return &Service{
		storage:     storage,
		repository:  repository,
		ocr:         extractor,
		searchIndex: searchIndex,
	}
}

func (s *Service) validate() error {
	if s == nil || s.storage == nil {
		return apperrors.ErrMissingBlobStorage
	}
	if s.repository == nil {
		return apperrors.ErrMissingRepository
	}
	return nil
}
