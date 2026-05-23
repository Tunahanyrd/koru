package document

import (
	"koru/internal/apperrors"
	"koru/internal/blob"
	"koru/internal/ocr"
	"koru/internal/search"
	"koru/internal/store/jobs"
)

type Service struct {
	storage     *blob.Storage
	repository  Repository
	ocr         ocr.Extractor
	searchIndex search.Index
	jobsRepo    jobs.Repository
}

func NewService(storage *blob.Storage, repository Repository, extractor ocr.Extractor, searchIndex search.Index, jobsRepo jobs.Repository) *Service {
	return &Service{
		storage:     storage,
		repository:  repository,
		ocr:         extractor,
		searchIndex: searchIndex,
		jobsRepo:    jobsRepo,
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
