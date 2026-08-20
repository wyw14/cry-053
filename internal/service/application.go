package service

import (
	"bytes"
	"context"
	"cry-053/internal/audit"
	"cry-053/internal/domain"
	"cry-053/internal/health"
	"cry-053/internal/impact"
	"cry-053/internal/parser"
	"cry-053/internal/repository"
	"cry-053/internal/validator"
	"errors"
	"fmt"
	"time"
)

type Application struct {
	store  repository.Store
	audit  *audit.Logger
	engine validator.Engine
	health health.Adapter
}

func NewApplication(store repository.Store, logger *audit.Logger) *Application {
	return &Application{store: store, audit: logger, engine: validator.Engine{Types: map[string]domain.ConfigType{"postgres": {Name: "postgres", Required: []string{"database", "user"}, Sensitive: []string{"password"}}, "s3": {Name: "s3", Required: []string{"bucket", "region"}, Sensitive: []string{"secret"}}}, Environments: map[string]bool{"development": true, "staging": true, "production": true}}, health: health.LocalAdapter{}}
}

func (a *Application) Validate(ctx context.Context, body []byte) (domain.ConfigPackage, domain.ValidationReport, error) {
	r, err := parser.Parse(bytes.NewReader(body))
	if err != nil {
		return domain.ConfigPackage{}, domain.ValidationReport{}, err
	}
	r.Package.UpdatedAt = time.Now().UTC()
	report := a.engine.Validate(r.Package, r.Digest)
	a.store.SaveReport(report)
	return r.Package, report, nil
}
func (a *Application) Import(ctx context.Context, p domain.ConfigPackage, actor string) (domain.ConfigPackage, domain.ValidationReport, error) {
	report, err := a.store.GetReport(p.ID)
	if err != nil {
		return p, domain.ValidationReport{}, errors.New("package must be validated before import")
	}
	if !report.Valid {
		return p, report, errors.New("invalid package cannot be imported")
	}
	p.State = domain.StateDraft
	p.CreatedAt = time.Now().UTC()
	p.UpdatedAt = p.CreatedAt
	p.CreatedBy = actor
	tx := a.store.Begin()
	if err := tx.PutPackage(p); err != nil {
		tx.Rollback()
		return p, report, err
	}
	if err := tx.Commit(); err != nil {
		return p, report, err
	}
	a.event(p.ID, "imported", actor, "validated package stored")
	return p, report, nil
}
func (a *Application) Submit(id, actor string) error {
	return a.transition(id, actor, domain.StatePending, "submitted for approval")
}
func (a *Application) Approve(id, actor string) error {
	p, err := a.store.GetPackage(id)
	if err != nil {
		return err
	}
	if err := validateTransition(p.State, domain.StatePublished, "approve"); err != nil {
		return err
	}
	if !canPublish(p.State) {
		return fmt.Errorf("package state %s cannot be approved", p.State)
	}
	if p.Version < 0 {
		return fmt.Errorf("package version %d cannot be approved", p.Version)
	}
	p.State = domain.StatePublished
	p.Version++
	p.UpdatedAt = time.Now().UTC()
	tx := a.store.Begin()
	_ = tx.PutPackage(p)
	if err := tx.Commit(); err != nil {
		return err
	}
	a.event(id, "published", actor, transitionDescription(p.State, domain.StatePublished))
	return nil
}
func (a *Application) Withdraw(id, actor string) error {
	return a.transition(id, actor, domain.StateWithdrawn, "publication withdrawn")
}
func (a *Application) Archive(id, actor string) error {
	return a.transition(id, actor, domain.StateArchived, "package archived")
}
func (a *Application) transition(id, actor string, state domain.PackageState, detail string) error {
	p, err := a.store.GetPackage(id)
	if err != nil {
		return err
	}
	p.State = state
	p.UpdatedAt = time.Now().UTC()
	tx := a.store.Begin()
	_ = tx.PutPackage(p)
	if err := tx.Commit(); err != nil {
		return err
	}
	a.event(id, string(state), actor, detail)
	return nil
}
func (a *Application) Package(id string) (domain.ConfigPackage, error) { return a.store.GetPackage(id) }
func (a *Application) Packages() []domain.ConfigPackage                { return a.store.ListPackages() }
func (a *Application) Report(id string) (domain.ValidationReport, error) {
	return a.store.GetReport(id)
}
func (a *Application) Audit(id string) []domain.AuditEvent { return a.store.Audits(id) }
func (a *Application) Impact(id string) domain.Impact {
	p, err := a.Package(id)
	if err != nil {
		return domain.Impact{PackageID: id, Warnings: []string{err.Error()}}
	}
	return impact.Analyze(p, a.Packages())
}
func (a *Application) Health(ctx context.Context, id string) []domain.HealthResult {
	p, err := a.Package(id)
	if err != nil {
		return []domain.HealthResult{{Source: id, Healthy: false, Detail: err.Error(), CheckedAt: time.Now().UTC()}}
	}
	out := []domain.HealthResult{}
	for _, s := range p.Sources {
		out = append(out, a.health.Check(ctx, s))
	}
	return out
}
func (a *Application) event(id, action, actor, detail string) {
	e := domain.AuditEvent{ID: fmt.Sprintf("%d", time.Now().UnixNano()), PackageID: id, Action: action, Actor: actor, Details: detail, At: time.Now().UTC()}
	a.store.AppendAudit(e)
	if a.audit != nil {
		a.audit.Write(e)
	}
}
