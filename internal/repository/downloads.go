package repository

import (
	"cry-053/internal/domain"
	"sync"
)

type DownloadStore struct {
	mu    sync.RWMutex
	items map[string]domain.DownloadRequest
}

func NewDownloadStore() *DownloadStore {
	return &DownloadStore{items: map[string]domain.DownloadRequest{}}
}
func (s *DownloadStore) Put(v domain.DownloadRequest) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[v.ID] = v
}
func (s *DownloadStore) Get(id string) (domain.DownloadRequest, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.items[id]
	return v, ok
}
func (s *DownloadStore) List() []domain.DownloadRequest {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.DownloadRequest{}
	for _, v := range s.items {
		out = append(out, v)
	}
	return out
}
