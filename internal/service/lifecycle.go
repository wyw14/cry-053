package service

import (
	"cry-053/internal/domain"
	"cry-053/internal/repository"
	"fmt"
	"time"
)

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
