package domain

import "time"

type EventType string

const (
	EventImported   EventType = "package.imported"
	EventValidated  EventType = "package.validated"
	EventSubmitted  EventType = "package.submitted"
	EventApproved   EventType = "package.approved"
	EventWithdrawn  EventType = "package.withdrawn"
	EventArchived   EventType = "package.archived"
	EventRolledBack EventType = "package.rolled_back"
)

type DomainEvent struct {
	ID          string
	Type        EventType
	AggregateID string
	Version     int
	Actor       string
	Payload     map[string]any
	OccurredAt  time.Time
}

func (e DomainEvent) IsLifecycleEvent() bool {
	switch e.Type {
	case EventImported, EventValidated, EventSubmitted, EventApproved, EventWithdrawn, EventArchived, EventRolledBack:
		return true
	}
	return false
}
