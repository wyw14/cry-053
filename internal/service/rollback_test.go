package service

import (
	"bytes"
	"cry-053/internal/audit"
	"cry-053/internal/domain"
	"cry-053/internal/repository"
	"testing"
	"time"
)

func TestRollbackAllowsUnexpiredVersion(t *testing.T) {
	s := repository.NewMemoryStore()
	a := NewApplication(s, audit.NewLogger(bytes.NewBuffer(nil)))
	future := time.Now().UTC().Add(time.Hour)
	tx := s.Begin()
	_ = tx.PutPackage(domain.ConfigPackage{ID: "pkg", Label: "current", State: domain.StatePublished})
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	snap := domain.ConfigPackage{ID: "pkg", Label: "previous", State: domain.StatePublished, ExpiresAt: &future}
	s.AddVersion(domain.Version{PackageID: "pkg", Number: 1, Snapshot: snap})
	if err := a.Rollback("pkg", 1, "operator"); err != nil {
		t.Fatal(err)
	}
	p, _ := a.Package("pkg")
	if p.Label != "previous" {
		t.Fatalf("rollback label=%q", p.Label)
	}
}
