package health

import (
	"context"
	"cry-053/internal/domain"
	"fmt"
	"time"
)

type Adapter interface {
	Check(context.Context, domain.DataSource) domain.HealthResult
}
type LocalAdapter struct{}

func (LocalAdapter) Check(ctx context.Context, s domain.DataSource) domain.HealthResult {
	select {
	case <-ctx.Done():
		return domain.HealthResult{Source: s.Name, Healthy: false, Detail: ctx.Err().Error(), CheckedAt: time.Now().UTC()}
	default:
	}
	if s.Endpoint == "" {
		return domain.HealthResult{Source: s.Name, Healthy: false, Detail: "endpoint missing", CheckedAt: time.Now().UTC()}
	}
	return domain.HealthResult{Source: s.Name, Healthy: true, Detail: fmt.Sprintf("local adapter accepted %s", s.Endpoint), CheckedAt: time.Now().UTC()}
}
