package domain

import "time"

type NotificationKind string

const (
	NotificationInfo     NotificationKind = "info"
	NotificationWarning  NotificationKind = "warning"
	NotificationCritical NotificationKind = "critical"
)

type Notification struct {
	ID        string
	Recipient string
	Kind      NotificationKind
	Title     string
	Body      string
	Read      bool
	CreatedAt time.Time
	ReadAt    *time.Time
}

func (n *Notification) MarkRead(now time.Time) { n.Read = true; n.ReadAt = &now }
