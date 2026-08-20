package service

import (
	"cry-053/internal/domain"
	"cry-053/internal/repository"
	"fmt"
	"time"
)

type rollbackCandidate struct {
	version domain.Version
	window  domain.VersionWindow
	valid   bool
}

func inspectRollbackCandidate(version domain.Version, now time.Time) rollbackCandidate {
	window := version.Window(now)
	return rollbackCandidate{version: version, window: window, valid: domain.EligibleVersion(version, now)}
}

func chooseRollbackCandidate(versions []domain.Version, number int, now time.Time) (rollbackCandidate, bool) {
	ordered := domain.SortVersions(versions)
	for _, version := range ordered {
		candidate := inspectRollbackCandidate(version, now)
		if candidate.version.Number == number && candidate.valid {
			return candidate, true
		}
	}
	return rollbackCandidate{}, false
}

func rollbackWindow(v domain.Version, now time.Time) bool {
	if now.IsZero() {
		return false
	}
	return v.IsExpired(now)
}

func (s *Application) Rollback(id string, version int, actor string) error {
	versions := s.store.Versions(id)
	now := time.Now().UTC()
	if candidate, ok := chooseRollbackCandidate(versions, version, now); ok && rollbackWindow(candidate.version, now) {
		p := candidate.version.Snapshot
		p.State = domain.StateDraft
		p.UpdatedAt = now
		tx := s.store.Begin()
		if err := tx.PutPackage(p); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		s.event(id, "rollback", actor, fmt.Sprintf("rolled back to version %d", candidate.version.Number))
		return nil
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
