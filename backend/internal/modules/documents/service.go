package documents

import (
	"time"

	"github.com/sahintoplusms/backend/internal/models"
	"gorm.io/gorm"
)

type Service struct {
	repo *Repository
	db   *gorm.DB
}

func NewService(repo *Repository, db *gorm.DB) *Service {
	return &Service{repo: repo, db: db}
}

func (s *Service) CreateDocument(userID, accountID uint, req CreateDocumentRequest) (*models.Document, error) {
	doc := &models.Document{
		AccountID:   accountID,
		UserID:      userID,
		Title:       req.Title,
		Type:        models.DocumentType(req.Type),
		Description: req.Description,
		FileURL:     req.FileURL,
		Status:      models.DocumentStatusPending,
	}

	if err := s.repo.Create(doc); err != nil {
		return nil, err
	}

	return s.repo.FindByID(doc.ID)
}

func (s *Service) GetDocument(id uint) (*models.Document, error) {
	return s.repo.FindByID(id)
}

func (s *Service) ListMyDocuments(accountID uint, page, perPage int, status string) ([]models.Document, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	return s.repo.ListByAccount(accountID, page, perPage, status)
}

func (s *Service) ListAllDocuments(page, perPage int, status string) ([]models.Document, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	return s.repo.ListAll(page, perPage, status)
}

func (s *Service) ApproveDocument(docID, reviewerID uint, note string) error {
	doc, err := s.repo.FindByID(docID)
	if err != nil {
		return err
	}

	now := time.Now()
	doc.Status = models.DocumentStatusApproved
	doc.ReviewNote = note
	doc.ReviewedBy = &reviewerID
	doc.ReviewedAt = &now

	return s.repo.Update(doc)
}

func (s *Service) RejectDocument(docID, reviewerID uint, note string) error {
	doc, err := s.repo.FindByID(docID)
	if err != nil {
		return err
	}

	now := time.Now()
	doc.Status = models.DocumentStatusRejected
	doc.ReviewNote = note
	doc.ReviewedBy = &reviewerID
	doc.ReviewedAt = &now

	return s.repo.Update(doc)
}

func (s *Service) DeleteDocument(id, accountID uint) error {
	doc, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if doc.AccountID != accountID {
		return gorm.ErrRecordNotFound
	}

	if doc.Status != models.DocumentStatusPending {
		return gorm.ErrRecordNotFound
	}

	return s.repo.Delete(id)
}

func (s *Service) GetPendingCount() (int64, error) {
	return s.repo.GetPendingCount()
}
