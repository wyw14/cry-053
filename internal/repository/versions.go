package repository

import "cry-053/internal/domain"

func (s *MemoryStore) AddVersion(v domain.Version) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.versions[v.PackageID] = append(s.versions[v.PackageID], v)
}
