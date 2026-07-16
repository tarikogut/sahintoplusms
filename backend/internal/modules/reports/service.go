package reports

import (
	"strconv"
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

func (s *Service) GetSMSReport(accountID uint, req SMSReportRequest) (*MonthlyReport, error) {
	start, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return nil, err
	}
	end, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return nil, err
	}

	dailyMap, err := s.repo.GetDailySMSCounts(accountID, req.StartDate, req.EndDate)
	if err != nil {
		return nil, err
	}

	var dailyReports []DailyReport
	var totalSent, totalDelivered, totalFailed int64
	var totalCost float64

	current := start
	for !current.After(end) {
		dateStr := current.Format("2006-01-02")
		counts, ok := dailyMap[dateStr]
		if !ok {
			counts = make(map[string]int64)
		}

		sent := counts["SENT"] + counts["DELIVERED"]
		delivered := counts["DELIVERED"]
		failed := counts["FAILED"]
		pending := counts["PENDING"] + counts["QUEUED"] + counts["SCHEDULED"]
		cost := float64(counts["cost"]) / 100.0

		var deliveryRate float64
		if sent > 0 {
			deliveryRate = float64(delivered) / float64(sent) * 100
		}

		dailyReports = append(dailyReports, DailyReport{
			Date:           dateStr,
			TotalSent:      sent,
			TotalDelivered: delivered,
			TotalFailed:    failed,
			TotalPending:   pending,
			TotalCost:      cost,
			DeliveryRate:   deliveryRate,
		})

		totalSent += sent
		totalDelivered += delivered
		totalFailed += failed
		totalCost += cost

		current = current.AddDate(0, 0, 1)
	}

	var avgDeliveryRate float64
	if totalSent > 0 {
		avgDeliveryRate = float64(totalDelivered) / float64(totalSent) * 100
	}

	return &MonthlyReport{
		Year:           start.Year(),
		Month:          int(start.Month()),
		DailyReports:   dailyReports,
		TotalSent:      totalSent,
		TotalDelivered: totalDelivered,
		TotalFailed:    totalFailed,
		TotalCost:      totalCost,
		AvgDeliveryRate: avgDeliveryRate,
	}, nil
}

func (s *Service) GetDeliveryReports(accountID uint, req DeliveryReportRequest) ([]DeliveryReportItem, int64, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PerPage < 1 || req.PerPage > 100 {
		req.PerPage = 20
	}

	messages, total, err := s.repo.GetDeliveryReports(accountID, req.StartDate, req.EndDate, req.Status, req.Page, req.PerPage)
	if err != nil {
		return nil, 0, err
	}

	items := make([]DeliveryReportItem, len(messages))
	for i, msg := range messages {
		items[i] = DeliveryReportItem{
			ID:            msg.ID,
			Recipient:     msg.Recipient,
			SenderID:      msg.SenderID,
			Status:        string(msg.Status),
			ProviderMsgID: msg.ProviderMsgID,
			SentAt:        msg.SentAt,
			DeliveredAt:   msg.DeliveredAt,
			FailedAt:      msg.FailedAt,
			ErrorMessage:  msg.ErrorMessage,
			Cost:          msg.Cost,
		}
	}

	return items, total, nil
}

func (s *Service) GetBalanceReports() ([]BalanceReport, error) {
	return s.repo.GetBalanceReports()
}

func (s *Service) GetTransferReports(req TransferReportRequest) ([]TransferReportItem, int64, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PerPage < 1 || req.PerPage > 100 {
		req.PerPage = 20
	}

	transactions, total, err := s.repo.GetTransferReports(req.StartDate, req.EndDate, req.Page, req.PerPage)
	if err != nil {
		return nil, 0, err
	}

	items := make([]TransferReportItem, len(transactions))
	for i, tx := range transactions {
		var fromAccount, toAccount string
		if tx.RelatedAccountID != nil {
			var account models.Account
			s.db.First(&account, *tx.RelatedAccountID)
			fromAccount = account.CompanyName
		}
		var wallet models.Wallet
		s.db.First(&wallet, tx.WalletID)
		var account models.Account
		s.db.First(&account, wallet.AccountID)
		toAccount = account.CompanyName

		_ = fromAccount
		_ = toAccount

		items[i] = TransferReportItem{
			ID:          tx.ID,
			FromAccount: fromAccount,
			ToAccount:   toAccount,
			Amount:      tx.Amount,
			Description: tx.Description,
			CreatedAt:   tx.CreatedAt,
		}
	}

	return items, total, nil
}

func (s *Service) GetOverviewReport() (*OverviewReport, error) {
	return s.repo.GetOverviewReport()
}

func ParseUint(s string) uint {
	id, _ := strconv.ParseUint(s, 10, 32)
	return uint(id)
}
