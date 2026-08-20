package repository

import (
	"cry-053/internal/domain"
	"sync"
)

type ReportStore struct {
	mu    sync.RWMutex
	items map[string][]domain.ImportReport
}

func NewReportStore() *ReportStore { return &ReportStore{items: map[string][]domain.ImportReport{}} }
func (s *ReportStore) Add(r domain.ImportReport) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[r.PackageID] = append(s.items[r.PackageID], r)
}
func (s *ReportStore) List(id string) []domain.ImportReport {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.ImportReport(nil), s.items[id]...)
}
