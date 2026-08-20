package repository

import (
	"cry-053/internal/domain"
	"strings"
)

func (s *MemoryStore) Query(q domain.PackageQuery) domain.QueryPage {
	all := s.ListPackages()
	filtered := make([]domain.ConfigPackage, 0, len(all))
	for _, p := range all {
		if q.State != "" && p.State != q.State {
			continue
		}
		if q.Label != "" && !strings.Contains(strings.ToLower(p.Label), strings.ToLower(q.Label)) {
			continue
		}
		if q.Text != "" && !strings.Contains(strings.ToLower(p.ID+" "+p.Label), strings.ToLower(q.Text)) {
			continue
		}
		filtered = append(filtered, p)
	}
	start := q.Offset
	if start < 0 {
		start = 0
	}
	if start > len(filtered) {
		start = len(filtered)
	}
	end := len(filtered)
	if q.Limit > 0 && start+q.Limit < end {
		end = start + q.Limit
	}
	return domain.QueryPage{Items: filtered[start:end], Total: len(filtered), Offset: start, Limit: q.Limit}
}
