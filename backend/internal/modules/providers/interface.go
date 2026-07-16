package providers

import (
	"context"
	"time"
)

type SMSProvider interface {
	Send(ctx context.Context, req SendRequest) (*SendResponse, error)
	CheckDelivery(ctx context.Context, messageID string) (DeliveryStatus, error)
	GetBalance(ctx context.Context) (float64, error)
}

type SendRequest struct {
	Recipient  string
	Message    string
	SenderID   string
	IsFlash    bool
	IsUnicode  bool
}

type SendResponse struct {
	MessageID string
	Success   bool
	Error     string
}

type DeliveryStatus struct {
	Status       string
	DeliveredAt  *time.Time
	ErrorMessage string
}
