package providers

import (
	"context"
	"fmt"
	"time"
)

type MockProvider struct{}

func NewMockProvider() *MockProvider {
	return &MockProvider{}
}

func (m *MockProvider) Send(ctx context.Context, req SendRequest) (*SendResponse, error) {
	fmt.Printf("[MOCK PROVIDER] Sending SMS to %s from %s: %s\n", req.Recipient, req.SenderID, req.Message)

	messageID := fmt.Sprintf("mock-%d", time.Now().UnixNano())

	return &SendResponse{
		MessageID: messageID,
		Success:   true,
		Error:     "",
	}, nil
}

func (m *MockProvider) CheckDelivery(ctx context.Context, messageID string) (DeliveryStatus, error) {
	return DeliveryStatus{
		Status:       "delivered",
		DeliveredAt:  timePtr(time.Now()),
		ErrorMessage: "",
	}, nil
}

func (m *MockProvider) GetBalance(ctx context.Context) (float64, error) {
	return 999999.99, nil
}

func timePtr(t time.Time) *time.Time {
	return &t
}
