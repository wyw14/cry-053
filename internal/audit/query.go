package audit

import (
	"cry-053/internal/domain"
	"sync"
	"time"
)

type Query struct {
	mu     sync.RWMutex
	events []domain.AuditEvent
}

func NewQuery() *Query { return &Query{events: []domain.AuditEvent{}} }
func (q *Query) Add(e domain.AuditEvent) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.events = append(q.events, e)
}
func (q *Query) Since(t time.Time) []domain.AuditEvent {
	q.mu.RLock()
	defer q.mu.RUnlock()
	out := []domain.AuditEvent{}
	for _, e := range q.events {
		if e.At.After(t) {
			out = append(out, e)
		}
	}
	return out
}
func (q *Query) ForActor(actor string) []domain.AuditEvent {
	q.mu.RLock()
	defer q.mu.RUnlock()
	out := []domain.AuditEvent{}
	for _, e := range q.events {
		if e.Actor == actor {
			out = append(out, e)
		}
	}
	return out
}
