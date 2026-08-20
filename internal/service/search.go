package service

import (
	"cry-053/internal/domain"
	"cry-053/internal/repository"
)

type SearchService struct{ store *repository.MemoryStore }

func NewSearchService(s *repository.MemoryStore) *SearchService        { return &SearchService{store: s} }
func (s *SearchService) Search(q domain.PackageQuery) domain.QueryPage { return s.store.Query(q) }
