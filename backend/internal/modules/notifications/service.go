package notifications

import (
	"github.com/sahintoplusms/backend/internal/models"
	"github.com/sahintoplusms/backend/internal/pkg/errors"
	"gorm.io/gorm"
)

type Service struct {
	repo *Repository
	db   *gorm.DB
}

func NewService(repo *Repository, db *gorm.DB) *Service {
	return &Service{repo: repo, db: db}
}

func (s *Service) CreateNotification(userID uint, title, message, notifType string) (*models.Notification, error) {
	notification := models.Notification{
		UserID:  userID,
		Title:   title,
		Message: message,
		Type:    models.NotificationType(notifType),
		IsRead:  false,
	}

	if err := s.repo.CreateNotification(&notification); err != nil {
		return nil, err
	}

	return &notification, nil
}

func (s *Service) GetNotification(notificationID uint) (*models.Notification, error) {
	notification, err := s.repo.FindNotificationByID(notificationID)
	if err != nil {
		return nil, errors.ErrNotFound
	}
	return notification, nil
}

func (s *Service) ListNotifications(userID uint, page, perPage int, unreadOnly bool) ([]models.Notification, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	return s.repo.ListNotifications(userID, page, perPage, unreadOnly)
}

func (s *Service) MarkAsRead(notificationID, userID uint) error {
	notification, err := s.repo.FindNotificationByID(notificationID)
	if err != nil {
		return errors.ErrNotFound
	}
	if notification.UserID != userID {
		return errors.ErrNotFound
	}
	return s.repo.MarkAsRead(notificationID)
}

func (s *Service) MarkAllAsRead(userID uint) error {
	return s.repo.MarkAllAsRead(userID)
}

func (s *Service) DeleteNotification(notificationID, userID uint) error {
	notification, err := s.repo.FindNotificationByID(notificationID)
	if err != nil {
		return errors.ErrNotFound
	}
	if notification.UserID != userID {
		return errors.ErrNotFound
	}
	return s.repo.DeleteNotification(notificationID)
}

func (s *Service) GetUnreadCount(userID uint) int64 {
	return s.repo.CountUnread(userID)
}
