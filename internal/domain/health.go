package domain

import "time"

type HealthPolicy struct {
	TimeoutSeconds  int
	Required        bool
	AllowedStatuses []string
}
type HealthCheck struct {
	ID        string
	PackageID string
	Source    string
	Result    HealthResult
	Policy    HealthPolicy
	CreatedAt time.Time
}

func (h HealthCheck) Passes() bool { return h.Result.Healthy || !h.Policy.Required }
