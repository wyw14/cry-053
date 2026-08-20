package repository

import (
	"cry-053/internal/domain"
	"sync"
)

type ApprovalStore struct {
	mu    sync.RWMutex
	items map[string][]domain.Approval
}

func NewApprovalStore() *ApprovalStore { return &ApprovalStore{items: map[string][]domain.Approval{}} }
func (s *ApprovalStore) Add(a domain.Approval) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[a.PackageID] = append(s.items[a.PackageID], a)
}
func (s *ApprovalStore) List(id string) []domain.Approval {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Approval(nil), s.items[id]...)
}
func (s *ApprovalStore) Latest(id string) (domain.Approval, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v := s.items[id]
	if len(v) == 0 {
		return domain.Approval{}, false
	}
	return v[len(v)-1], true
}
