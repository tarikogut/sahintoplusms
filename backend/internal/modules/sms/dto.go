package sms

import "time"

type SendSMSRequest struct {
	Recipients  []string   `json:"recipients" binding:"required,min=1"`
	Message     string     `json:"message" binding:"required"`
	SenderID    string     `json:"sender_id" binding:"required"`
	IsFlash     bool       `json:"is_flash"`
	ScheduledAt *time.Time `json:"scheduled_at"`
	TemplateID  *uint      `json:"template_id"`
}

type BulkSMSRequest struct {
	Recipients  []string   `json:"recipients" binding:"required,min=1"`
	Message     string     `json:"message" binding:"required"`
	SenderID    string     `json:"sender_id" binding:"required"`
	BatchName   string     `json:"batch_name"`
	ScheduledAt *time.Time `json:"scheduled_at"`
}

type SMSEstimateRequest struct {
	Recipients []string `json:"recipients" binding:"required"`
	Message    string   `json:"message" binding:"required"`
}

type SMSEstimateResponse struct {
	TotalRecipients int     `json:"total_recipients"`
	PartsPerMessage int     `json:"parts_per_message"`
	TotalParts      int     `json:"total_parts"`
	IsUnicode       bool    `json:"is_unicode"`
	EstimatedCost   float64 `json:"estimated_cost"`
}

type MessageResponse struct {
	ID            uint       `json:"id"`
	Recipient     string     `json:"recipient"`
	SenderID      string     `json:"sender_id"`
	Message       string     `json:"message"`
	Status        string     `json:"status"`
	PartCount     int        `json:"part_count"`
	IsFlash       bool       `json:"is_flash"`
	IsUnicode     bool       `json:"is_unicode"`
	Cost          float64    `json:"cost"`
	ProviderMsgID string     `json:"provider_msg_id"`
	ScheduledAt   *time.Time `json:"scheduled_at"`
	SentAt        *time.Time `json:"sent_at"`
	DeliveredAt   *time.Time `json:"delivered_at"`
	FailedAt      *time.Time `json:"failed_at"`
	ErrorMessage  string     `json:"error_message"`
	RetryCount    int        `json:"retry_count"`
	BatchID       *uint      `json:"batch_id"`
	CreatedAt     time.Time  `json:"created_at"`
}

type BatchResponse struct {
	ID             uint       `json:"id"`
	BatchName      string     `json:"batch_name"`
	TotalCount     int        `json:"total_count"`
	SentCount      int        `json:"sent_count"`
	DeliveredCount int        `json:"delivered_count"`
	FailedCount    int        `json:"failed_count"`
	PendingCount   int        `json:"pending_count"`
	TotalCost      float64    `json:"total_cost"`
	Status         string     `json:"status"`
	ScheduledAt    *time.Time `json:"scheduled_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

type MessageListFilter struct {
	Status    string `form:"status"`
	StartDate string `form:"start_date"`
	EndDate   string `form:"end_date"`
	Recipient string `form:"recipient"`
	Page      int    `form:"page,default=1"`
	PerPage   int    `form:"per_page,default=20"`
}

type StatsResponse struct {
	TotalSent      int64   `json:"total_sent"`
	TotalDelivered int64   `json:"total_delivered"`
	TotalFailed    int64   `json:"total_failed"`
	TotalPending   int64   `json:"total_pending"`
	TotalCost      float64 `json:"total_cost"`
	DeliveryRate   float64 `json:"delivery_rate"`
}

type DailyStats struct {
	Date      string `json:"date"`
	Sent      int64  `json:"sent"`
	Delivered int64  `json:"delivered"`
	Failed    int64  `json:"failed"`
	Pending   int64  `json:"pending"`
	Cost      float64 `json:"cost"`
}

type MonthlyStats struct {
	Year  int          `json:"year"`
	Month int          `json:"month"`
	Days  []DailyStats `json:"days"`
}
