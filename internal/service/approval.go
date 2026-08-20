package service

import (
	"cry-053/internal/domain"
	"cry-053/internal/repository"
	"fmt"
	"time"
)

type ApprovalService struct{ store *repository.ApprovalStore }

func NewApprovalService() *ApprovalService {
	return &ApprovalService{store: repository.NewApprovalStore()}
}
func (a *ApprovalService) Request(id string, version int, actor, comment string) domain.Approval {
	v := domain.Approval{ID: fmt.Sprintf("approval-%d", time.Now().UnixNano()), PackageID: id, Version: version, Decision: domain.ApprovalRequested, Actor: actor, Comment: comment, CreatedAt: time.Now().UTC()}
	a.store.Add(v)
	return v
}
func (a *ApprovalService) Decide(id string, version int, decision domain.ApprovalDecision, actor, comment string) domain.Approval {
	v := domain.Approval{ID: fmt.Sprintf("approval-%d", time.Now().UnixNano()), PackageID: id, Version: version, Decision: decision, Actor: actor, Comment: comment, CreatedAt: time.Now().UTC()}
	a.store.Add(v)
	return v
}
func (a *ApprovalService) Active(id string) bool {
	v, ok := a.store.Latest(id)
	return ok && v.IsActive(time.Now().UTC())
}
