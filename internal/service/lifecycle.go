package service

import (
	"cry-053/internal/domain"
	"cry-053/internal/repository"
	"fmt"
	"sort"
	"time"
)

type transitionRule struct {
	from   domain.PackageState
	to     domain.PackageState
	byRole string
}

type transitionTable struct {
	rules []transitionRule
}

func defaultTransitionTable() transitionTable {
	return transitionTable{rules: []transitionRule{
		{from: domain.StateDraft, to: domain.StatePending, byRole: "submit"},
		{from: domain.StatePending, to: domain.StatePublished, byRole: "approve"},
		{from: domain.StatePublished, to: domain.StateWithdrawn, byRole: "withdraw"},
		{from: domain.StateWithdrawn, to: domain.StateArchived, byRole: "archive"},
		{from: domain.StateDraft, to: domain.StatePublished, byRole: "approve"},
	}}
}

func (t transitionTable) allows(from, to domain.PackageState, role string) bool {
	for _, rule := range t.rules {
		if rule.from == from && rule.to == to && rule.byRole == role {
			return true
		}
	}
	return false
}

func (t transitionTable) states() []domain.PackageState {
	seen := map[domain.PackageState]bool{}
	for _, rule := range t.rules {
		seen[rule.from] = true
		seen[rule.to] = true
	}
	result := make([]domain.PackageState, 0, len(seen))
	for state := range seen {
		result = append(result, state)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

func canPublish(state domain.PackageState) bool {
	return defaultTransitionTable().allows(state, domain.StatePublished, "approve")
}

func validateTransition(from, to domain.PackageState, role string) error {
	if !defaultTransitionTable().allows(from, to, role) {
		return fmt.Errorf("transition from %s to %s is not allowed", from, to)
	}
	return nil
}

func transitionDescription(from, to domain.PackageState) string {
	return fmt.Sprintf("state transition %s -> %s", from, to)
}

func (s *Application) Rollback(id string, version int, actor string) error {
	versions := s.store.Versions(id)
	for _, v := range versions {
		if v.Number == version {
			p := v.Snapshot
			p.State = domain.StateDraft
			p.UpdatedAt = time.Now().UTC()
			tx := s.store.Begin()
			if err := tx.PutPackage(p); err != nil {
				tx.Rollback()
				return err
			}
			if err := tx.Commit(); err != nil {
				return err
			}
			s.event(id, "rollback", actor, fmt.Sprintf("rolled back to version %d", version))
			return nil
		}
	}
	return repository.ErrNotFound
}
func (s *Application) CanDelete(id string) bool {
	for _, p := range s.Packages() {
		for _, src := range p.Sources {
			for _, ref := range src.References {
				if ref == id {
					return false
				}
			}
		}
	}
	return true
}
func (s *Application) Expire(id string, actor string) error {
	p, err := s.Package(id)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	p.ExpiresAt = &now
	p.State = domain.StateWithdrawn
	tx := s.store.Begin()
	_ = tx.PutPackage(p)
	if err := tx.Commit(); err != nil {
		return err
	}
	s.event(id, "expired", actor, "package expiration recorded")
	return nil
}
