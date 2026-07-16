package reports

import "time"

type SMSReportRequest struct {
	StartDate string `form:"start_date" binding:"required"`
	EndDate   string `form:"end_date" binding:"required"`
	AccountID uint   `form:"account_id"`
}

type DailyReport struct {
	Date          string  `json:"date"`
	TotalSent     int64   `json:"total_sent"`
	TotalDelivered int64  `json:"total_delivered"`
	TotalFailed   int64   `json:"total_failed"`
	TotalPending  int64   `json:"total_pending"`
	TotalCost     float64 `json:"total_cost"`
	DeliveryRate  float64 `json:"delivery_rate"`
}

type MonthlyReport struct {
	Year          int          `json:"year"`
	Month         int          `json:"month"`
	DailyReports  []DailyReport `json:"daily_reports"`
	TotalSent     int64        `json:"total_sent"`
	TotalDelivered int64       `json:"total_delivered"`
	TotalFailed   int64        `json:"total_failed"`
	TotalCost     float64      `json:"total_cost"`
	AvgDeliveryRate float64    `json:"avg_delivery_rate"`
}

type DeliveryReportRequest struct {
	StartDate string `form:"start_date"`
	EndDate   string `form:"end_date"`
	Status    string `form:"status"`
	Page      int    `form:"page,default=1"`
	PerPage   int    `form:"per_page,default=20"`
}

type DeliveryReportItem struct {
	ID            uint       `json:"id"`
	Recipient     string     `json:"recipient"`
	SenderID      string     `json:"sender_id"`
	Status        string     `json:"status"`
	ProviderMsgID string     `json:"provider_msg_id"`
	SentAt        *time.Time `json:"sent_at"`
	DeliveredAt   *time.Time `json:"delivered_at"`
	FailedAt      *time.Time `json:"failed_at"`
	ErrorMessage  string     `json:"error_message"`
	Cost          float64    `json:"cost"`
}

type BalanceReport struct {
	AccountID       uint    `json:"account_id"`
	AccountName     string  `json:"account_name"`
	CurrentBalance  float64 `json:"current_balance"`
	TotalSpent      float64 `json:"total_spent"`
	TotalDeposited  float64 `json:"total_deposited"`
	TotalSMSCount   int64   `json:"total_sms_count"`
	AvgCostPerSMS   float64 `json:"avg_cost_per_sms"`
}

type TransferReportRequest struct {
	StartDate string `form:"start_date"`
	EndDate   string `form:"end_date"`
	Page      int    `form:"page,default=1"`
	PerPage   int    `form:"per_page,default=20"`
}

type TransferReportItem struct {
	ID            uint      `json:"id"`
	FromAccount   string    `json:"from_account"`
	ToAccount     string    `json:"to_account"`
	Amount        float64   `json:"amount"`
	Description   string    `json:"description"`
	CreatedAt     time.Time `json:"created_at"`
}

type OverviewReport struct {
	TotalAccounts    int64   `json:"total_accounts"`
	TotalSMS         int64   `json:"total_sms"`
	TotalDelivered   int64   `json:"total_delivered"`
	TotalFailed      int64   `json:"total_failed"`
	TotalRevenue     float64 `json:"total_revenue"`
	DeliveryRate     float64 `json:"delivery_rate"`
	ActiveAccounts   int64   `json:"active_accounts"`
	TotalContacts    int64   `json:"total_contacts"`
}
