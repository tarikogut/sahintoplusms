package accounts

import (
	"time"

	"github.com/sahintoplusms/backend/internal/models"
)

type CreateAccountRequest struct {
	ParentID         *uint                `json:"parent_id"`
	AccountType      models.AccountType   `json:"account_type" binding:"required"`
	CompanyName      string               `json:"company_name" binding:"required"`
	CompanyCode      string               `json:"company_code" binding:"required"`
	TaxNumber        string               `json:"tax_number"`
	TaxOffice        string               `json:"tax_office"`
	AuthorizedPerson string               `json:"authorized_person"`
	Phone            string               `json:"phone"`
	Mobile           string               `json:"mobile"`
	Email            string               `json:"email"`
	Address          string               `json:"address"`
	City             string               `json:"city"`
	District         string               `json:"district"`
	Country          string               `json:"country"`
}

type UpdateAccountRequest struct {
	ParentID         *uint                `json:"parent_id"`
	AccountType      models.AccountType   `json:"account_type"`
	CompanyName      string               `json:"company_name"`
	CompanyCode      string               `json:"company_code"`
	TaxNumber        string               `json:"tax_number"`
	TaxOffice        string               `json:"tax_office"`
	AuthorizedPerson string               `json:"authorized_person"`
	Phone            string               `json:"phone"`
	Mobile           string               `json:"mobile"`
	Email            string               `json:"email"`
	Address          string               `json:"address"`
	City             string               `json:"city"`
	District         string               `json:"district"`
	Country          string               `json:"country"`
}

type AccountResponse struct {
	ID               uint               `json:"id"`
	ParentID         *uint              `json:"parent_id"`
	AccountType      models.AccountType `json:"account_type"`
	CompanyName      string             `json:"company_name"`
	CompanyCode      string             `json:"company_code"`
	TaxNumber        string             `json:"tax_number"`
	TaxOffice        string             `json:"tax_office"`
	AuthorizedPerson string             `json:"authorized_person"`
	Phone            string             `json:"phone"`
	Mobile           string             `json:"mobile"`
	Email            string             `json:"email"`
	Address          string             `json:"address"`
	City             string             `json:"city"`
	District         string             `json:"district"`
	Country          string             `json:"country"`
	Status           string             `json:"status"`
	ChildrenCount    int64              `json:"children_count"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`
}

type AccountListResponse struct {
	Items []AccountResponse `json:"items"`
	Total int64             `json:"total"`
	Page  int               `json:"page"`
	Limit int               `json:"limit"`
}

type AccountTreeNode struct {
	ID            uint               `json:"id"`
	ParentID      *uint              `json:"parent_id"`
	AccountType   models.AccountType `json:"account_type"`
	CompanyName   string             `json:"company_name"`
	CompanyCode   string             `json:"company_code"`
	ChildrenCount int64              `json:"children_count"`
	Children      []AccountTreeNode  `json:"children"`
}

func ToAccountResponse(account *models.Account, childrenCount int64) AccountResponse {
	return AccountResponse{
		ID:               account.ID,
		ParentID:         account.ParentID,
		AccountType:      account.AccountType,
		CompanyName:      account.CompanyName,
		CompanyCode:      account.CompanyCode,
		TaxNumber:        account.TaxNumber,
		TaxOffice:        account.TaxOffice,
		AuthorizedPerson: account.AuthorizedPerson,
		Phone:            account.Phone,
		Mobile:           account.Mobile,
		Email:            account.Email,
		Address:          account.Address,
		City:             account.City,
		District:         account.District,
		Country:          account.Country,
		Status:           account.Status,
		ChildrenCount:    childrenCount,
		CreatedAt:        account.CreatedAt,
		UpdatedAt:        account.UpdatedAt,
	}
}

func ToAccountTreeNode(account *models.Account, childrenCount int64, children []AccountTreeNode) AccountTreeNode {
	return AccountTreeNode{
		ID:            account.ID,
		ParentID:      account.ParentID,
		AccountType:   account.AccountType,
		CompanyName:   account.CompanyName,
		CompanyCode:   account.CompanyCode,
		ChildrenCount: childrenCount,
		Children:      children,
	}
}
