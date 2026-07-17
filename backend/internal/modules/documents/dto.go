package documents

import (
	"time"

	"github.com/sahintoplusms/backend/internal/models"
)

type CreateDocumentRequest struct {
	Title       string `json:"title" binding:"required"`
	Type        string `json:"type" binding:"required"`
	Description string `json:"description"`
	FileURL     string `json:"file_url"`
}

type ReviewDocumentRequest struct {
	Note string `json:"note"`
}

type DocumentResponse struct {
	ID          uint                  `json:"id"`
	AccountID   uint                  `json:"account_id"`
	AccountName string                `json:"account_name"`
	UserID      uint                  `json:"user_id"`
	UserName    string                `json:"user_name"`
	Title       string                `json:"title"`
	Type        models.DocumentType   `json:"type"`
	Description string                `json:"description"`
	FileURL     string                `json:"file_url"`
	Status      models.DocumentStatus `json:"status"`
	ReviewNote  string                `json:"review_note"`
	ReviewedBy  *uint                 `json:"reviewed_by"`
	ReviewedAt  *time.Time            `json:"reviewed_at"`
	CreatedAt   time.Time             `json:"created_at"`
	UpdatedAt   time.Time             `json:"updated_at"`
}

func ToDocumentResponse(doc *models.Document) DocumentResponse {
	accountName := ""
	if doc.Account.ID > 0 {
		accountName = doc.Account.CompanyName
	}
	userName := ""
	if doc.User.ID > 0 {
		userName = doc.User.FirstName + " " + doc.User.LastName
	}
	return DocumentResponse{
		ID:          doc.ID,
		AccountID:   doc.AccountID,
		AccountName: accountName,
		UserID:      doc.UserID,
		UserName:    userName,
		Title:       doc.Title,
		Type:        doc.Type,
		Description: doc.Description,
		FileURL:     doc.FileURL,
		Status:      doc.Status,
		ReviewNote:  doc.ReviewNote,
		ReviewedBy:  doc.ReviewedBy,
		ReviewedAt:  doc.ReviewedAt,
		CreatedAt:   doc.CreatedAt,
		UpdatedAt:   doc.UpdatedAt,
	}
}
