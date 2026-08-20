package domain

import "time"

type ApprovalDecision string

const (
	ApprovalApproved  ApprovalDecision = "approved"
	ApprovalRejected  ApprovalDecision = "rejected"
	ApprovalRequested ApprovalDecision = "requested"
)

type Approval struct {
	ID        string
	PackageID string
	Version   int
	Decision  ApprovalDecision
	Actor     string
	Comment   string
	CreatedAt time.Time
	ExpiresAt *time.Time
}

func (a Approval) IsActive(now time.Time) bool {
	return a.Decision == ApprovalApproved && (a.ExpiresAt == nil || now.Before(*a.ExpiresAt))
}
