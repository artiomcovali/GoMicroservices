package notification

import (
	"context"
	"log"

	"github.com/artiomcovali/rideshare/internal/models"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, req models.CreateNotificationRequest) (*models.Notification, error) {
	notif := &models.Notification{
		UserID:  req.UserID,
		Type:    req.Type,
		Message: req.Message,
	}

	if err := s.repo.Create(ctx, notif); err != nil {
		return nil, err
	}

	log.Printf("[notification] sent type=%s to user=%d: %s", notif.Type, notif.UserID, notif.Message)
	return notif, nil
}

func (s *Service) ListByUser(ctx context.Context, userID int) ([]models.Notification, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *Service) MarkAsRead(ctx context.Context, notifID, userID int) error {
	return s.repo.MarkAsRead(ctx, notifID, userID)
}
