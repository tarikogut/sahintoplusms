package phonebook

import "time"

type CreateContactRequest struct {
	Phone     string   `json:"phone" binding:"required"`
	FirstName string   `json:"first_name"`
	LastName  string   `json:"last_name"`
	Email     string   `json:"email"`
	Company   string   `json:"company"`
	Tags      string   `json:"tags"`
	GroupIDs  []uint   `json:"group_ids"`
}

type UpdateContactRequest struct {
	Phone     string   `json:"phone"`
	FirstName string   `json:"first_name"`
	LastName  string   `json:"last_name"`
	Email     string   `json:"email"`
	Company   string   `json:"company"`
	Tags      string   `json:"tags"`
	IsActive  *bool    `json:"is_active"`
	GroupIDs  []uint   `json:"group_ids"`
}

type ContactResponse struct {
	ID        uint       `json:"id"`
	Phone     string     `json:"phone"`
	FirstName string     `json:"first_name"`
	LastName  string     `json:"last_name"`
	Email     string     `json:"email"`
	Company   string     `json:"company"`
	Tags      string     `json:"tags"`
	IsActive  bool       `json:"is_active"`
	Groups    []GroupResponse `json:"groups,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

type CreateGroupRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type UpdateGroupRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type GroupResponse struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Count       int    `json:"count"`
}

type ImportRequest struct {
	GroupIDs []uint `json:"group_ids"`
}

type ContactListFilter struct {
	Search    string `form:"search"`
	GroupID   uint   `form:"group_id"`
	IsActive  *bool  `form:"is_active"`
	Page      int    `form:"page,default=1"`
	PerPage   int    `form:"per_page,default=20"`
}

type SearchRequest struct {
	Query string `form:"q" binding:"required"`
	Page  int    `form:"page,default=1"`
	PerPage int  `form:"per_page,default=20"`
}
