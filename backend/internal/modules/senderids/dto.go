package senderids

import "time"

type CreateSenderIDRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type UpdateSenderIDRequest struct {
	Description string `json:"description"`
}

type SenderIDResponse struct {
	ID              uint       `json:"id"`
	Name            string     `json:"name"`
	Status          string     `json:"status"`
	Description     string     `json:"description"`
	RejectionReason string     `json:"rejection_reason"`
	ApprovedAt      *time.Time `json:"approved_at"`
	CreatedAt       time.Time  `json:"created_at"`
}

type ApproveRequest struct {
	Status string `json:"status" binding:"required"`
	Reason string `json:"reason"`
}
