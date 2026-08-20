package service

import (
	"bytes"
	"cry-053/internal/audit"
	"cry-053/internal/domain"
	"cry-053/internal/repository"
	"testing"
)

func TestApproveRequiresPendingState(t *testing.T) {
	s := repository.NewMemoryStore()
	a := NewApplication(s, audit.NewLogger(bytes.NewBuffer(nil)))
	tx := s.Begin()
	_ = tx.PutPackage(domain.ConfigPackage{ID: "draft-only", State: domain.StateDraft})
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := a.Approve("draft-only", "reviewer"); err == nil {
		t.Fatal("draft package was approved")
	}
	p, _ := a.Package("draft-only")
	if p.State != domain.StateDraft {
		t.Fatalf("state changed to %s", p.State)
	}
}
