package repository

import (
	"cry-053/internal/domain"
	"sync"
)

type NotificationStore struct {
	mu    sync.RWMutex
	items map[string][]domain.Notification
}

func NewNotificationStore() *NotificationStore {
	return &NotificationStore{items: map[string][]domain.Notification{}}
}
func (s *NotificationStore) Add(n domain.Notification) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[n.Recipient] = append(s.items[n.Recipient], n)
}
func (s *NotificationStore) Unread(recipient string) []domain.Notification {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.Notification{}
	for _, n := range s.items[recipient] {
		if !n.Read {
			out = append(out, n)
		}
	}
	return out
}
func (s *NotificationStore) MarkRead(recipient, id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.items[recipient] {
		if s.items[recipient][i].ID == id {
			s.items[recipient][i].MarkRead(nowUTC())
			return true
		}
	}
	return false
}
