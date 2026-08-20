package repository

import (
	"cry-053/internal/domain"
	"sync"
)

type EventStore struct {
	mu     sync.RWMutex
	events []domain.DomainEvent
}

func NewEventStore() *EventStore { return &EventStore{events: []domain.DomainEvent{}} }
func (s *EventStore) Append(e domain.DomainEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, e)
}
func (s *EventStore) List(id string) []domain.DomainEvent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.DomainEvent{}
	for _, e := range s.events {
		if id == "" || e.AggregateID == id {
			out = append(out, e)
		}
	}
	return out
}
func (s *EventStore) Count(id string) int { return len(s.List(id)) }
