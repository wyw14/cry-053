package service

import (
	"context"
	"cry-053/internal/domain"
)

func (s *Application) HealthSummary(ctx context.Context, id string) (bool, []domain.HealthResult) {
	v := s.Health(ctx, id)
	ok := len(v) > 0
	for _, r := range v {
		if !r.Healthy {
			ok = false
		}
	}
	return ok, v
}
