package service

import (
	"cry-053/internal/domain"
	"cry-053/internal/repository"
	"fmt"
	"time"
)

type NotificationService struct{ store *repository.NotificationStore }

func NewNotificationService() *NotificationService {
	return &NotificationService{store: repository.NewNotificationStore()}
}
func (s *NotificationService) Notify(recipient string, kind domain.NotificationKind, title, body string) domain.Notification {
	n := domain.Notification{ID: fmt.Sprintf("notification-%d", time.Now().UnixNano()), Recipient: recipient, Kind: kind, Title: title, Body: body, CreatedAt: time.Now().UTC()}
	s.store.Add(n)
	return n
}
func (s *NotificationService) Unread(recipient string) []domain.Notification {
	return s.store.Unread(recipient)
}
func (s *NotificationService) MarkRead(recipient, id string) bool {
	return s.store.MarkRead(recipient, id)
}
