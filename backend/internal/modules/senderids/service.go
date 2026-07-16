package senderids

import (
	"time"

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

func (s *Service) CreateSenderID(accountID uint, req CreateSenderIDRequest) (*SenderIDResponse, error) {
	existing, _ := s.repo.FindByName(accountID, req.Name)
	if existing != nil {
		return nil, errors.ErrAlreadyExists
	}

	senderID := models.SenderID{
		AccountID:   accountID,
		Name:        req.Name,
		Description: req.Description,
		Status:      models.SenderIDStatusPending,
	}

	if err := s.repo.CreateSenderID(&senderID); err != nil {
		return nil, err
	}

	return s.toResponse(&senderID), nil
}

func (s *Service) GetSenderID(accountID, senderIDID uint) (*SenderIDResponse, error) {
	senderID, err := s.repo.FindSenderIDByID(senderIDID)
	if err != nil {
		return nil, errors.ErrNotFound
	}

	role := ""
	_ = role
	if senderID.AccountID != accountID {
		return nil, errors.ErrNotFound
	}

	return s.toResponse(senderID), nil
}

func (s *Service) GetSenderIDByID(senderIDID uint) (*SenderIDResponse, error) {
	senderID, err := s.repo.FindSenderIDByID(senderIDID)
	if err != nil {
		return nil, errors.ErrNotFound
	}
	return s.toResponse(senderID), nil
}

func (s *Service) ListSenderIDs(accountID uint, page, perPage int) ([]SenderIDResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	senderIDs, total, err := s.repo.ListSenderIDs(accountID, page, perPage)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]SenderIDResponse, len(senderIDs))
	for i, sid := range senderIDs {
		responses[i] = *s.toResponse(&sid)
	}

	return responses, total, nil
}

func (s *Service) ListAllSenderIDs(page, perPage int) ([]SenderIDResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	senderIDs, total, err := s.repo.ListAllSenderIDs(page, perPage)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]SenderIDResponse, len(senderIDs))
	for i, sid := range senderIDs {
		responses[i] = *s.toResponse(&sid)
	}

	return responses, total, nil
}

func (s *Service) ApproveSenderID(senderIDID uint, req ApproveRequest) error {
	senderID, err := s.repo.FindSenderIDByID(senderIDID)
	if err != nil {
		return errors.ErrNotFound
	}

	now := time.Now()
	switch req.Status {
	case "APPROVED":
		senderID.Status = models.SenderIDStatusApproved
		senderID.ApprovedAt = &now
	case "REJECTED":
		senderID.Status = models.SenderIDStatusRejected
		senderID.RejectionReason = req.Reason
	case "DISABLED":
		senderID.Status = models.SenderIDStatusDisabled
	default:
		return errors.ErrInvalidInput
	}

	return s.repo.UpdateSenderID(senderID)
}

func (s *Service) DeleteSenderID(accountID, senderIDID uint) error {
	senderID, err := s.repo.FindSenderIDByID(senderIDID)
	if err != nil {
		return errors.ErrNotFound
	}
	if senderID.AccountID != accountID {
		return errors.ErrNotFound
	}
	return s.repo.DeleteSenderID(senderIDID)
}

func (s *Service) toResponse(sid *models.SenderID) *SenderIDResponse {
	return &SenderIDResponse{
		ID:              sid.ID,
		Name:            sid.Name,
		Status:          string(sid.Status),
		Description:     sid.Description,
		RejectionReason: sid.RejectionReason,
		ApprovedAt:      sid.ApprovedAt,
		CreatedAt:       sid.CreatedAt,
	}
}
