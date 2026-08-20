package validator

import (
	"cry-053/internal/domain"
	"time"
)

type Engine struct {
	Types        map[string]domain.ConfigType
	Environments map[string]bool
}

func (e Engine) Validate(p domain.ConfigPackage, digest string) domain.ValidationReport {
	issues := append(Schema(p, e.Types), Dependencies(p)...)
	issues = append(issues, Environment(p, e.Environments)...)
	issues = append(issues, Conflicts(p)...)
	return domain.ValidationReport{PackageID: p.ID, Valid: len(issues) == 0, Issues: issues, CheckedAt: time.Now().UTC(), Digest: digest}
}
