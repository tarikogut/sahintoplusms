package reports

import (
	"time"

	"github.com/sahintoplusms/backend/internal/models"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetSMSReport(accountID uint, startDate, endDate string) ([]models.SMSMessage, error) {
	var messages []models.SMSMessage
	query := r.db.Model(&models.SMSMessage{})

	if accountID > 0 {
		query = query.Where("account_id = ?", accountID)
	}

	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return nil, err
	}
	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return nil, err
	}
	end = end.Add(24 * time.Hour)

	query = query.Where("created_at >= ? AND created_at < ?", start, end)

	if err := query.Find(&messages).Error; err != nil {
		return nil, err
	}

	return messages, nil
}

func (r *Repository) GetDailySMSCounts(accountID uint, startDate, endDate string) (map[string]map[string]int64, error) {
	type dailyResult struct {
		Date   string
		Status string
		Count  int64
		Cost   float64
	}

	var results []dailyResult

	start, _ := time.Parse("2006-01-02", startDate)
	end, _ := time.Parse("2006-01-02", endDate)
	end = end.Add(24 * time.Hour)

	query := r.db.Model(&models.SMSMessage{}).
		Select("TO_CHAR(created_at, 'YYYY-MM-DD') as date, status, COUNT(*) as count, COALESCE(SUM(cost), 0) as cost").
		Where("created_at >= ? AND created_at < ?", start, end)

	if accountID > 0 {
		query = query.Where("account_id = ?", accountID)
	}

	query = query.Group("date, status").Order("date ASC").Scan(&results)

	dailyMap := make(map[string]map[string]int64)
	for _, r := range results {
		if _, ok := dailyMap[r.Date]; !ok {
			dailyMap[r.Date] = make(map[string]int64)
		}
		dailyMap[r.Date][r.Status] = r.Count
		dailyMap[r.Date]["cost"] = int64(r.Cost * 100)
	}

	return dailyMap, nil
}

func (r *Repository) GetDeliveryReports(accountID uint, startDate, endDate, status string, page, perPage int) ([]models.SMSMessage, int64, error) {
	var messages []models.SMSMessage
	var total int64

	query := r.db.Model(&models.SMSMessage{})
	if accountID > 0 {
		query = query.Where("account_id = ?", accountID)
	}

	if startDate != "" {
		start, err := time.Parse("2006-01-02", startDate)
		if err == nil {
			query = query.Where("created_at >= ?", start)
		}
	}
	if endDate != "" {
		end, err := time.Parse("2006-01-02", endDate)
		if err == nil {
			query = query.Where("created_at <= ?", end.Add(24*time.Hour))
		}
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	query.Count(&total)

	offset := (page - 1) * perPage
	err := query.Order("created_at DESC").Offset(offset).Limit(perPage).Find(&messages).Error

	return messages, total, err
}

func (r *Repository) GetBalanceReports() ([]BalanceReport, error) {
	var reports []BalanceReport

	err := r.db.Model(&models.Wallet{}).
		Select(`
			wallets.user_id as account_id,
			users.username as account_name,
			wallets.balance as current_balance
		`).
		Joins("JOIN users ON users.id = wallets.user_id").
		Where("users.deleted_at IS NULL AND wallets.deleted_at IS NULL").
		Scan(&reports).Error

	if err != nil {
		return nil, err
	}

	for i := range reports {
		var totalSpent float64
		r.db.Model(&models.WalletTransaction{}).
			Where("wallet_id IN (SELECT id FROM wallets WHERE user_id = ?) AND type = 'deduction'", reports[i].AccountID).
			Select("COALESCE(ABS(SUM(amount)), 0)").
			Scan(&totalSpent)
		reports[i].TotalSpent = totalSpent

		var totalDeposited float64
		r.db.Model(&models.WalletTransaction{}).
			Where("wallet_id IN (SELECT id FROM wallets WHERE user_id = ?) AND type = 'deposit'", reports[i].AccountID).
			Select("COALESCE(SUM(amount), 0)").
			Scan(&totalDeposited)
		reports[i].TotalDeposited = totalDeposited

		var smsCount int64
		r.db.Model(&models.SMSMessage{}).Where("account_id = ?", reports[i].AccountID).Count(&smsCount)
		reports[i].TotalSMSCount = smsCount

		if smsCount > 0 {
			reports[i].AvgCostPerSMS = totalSpent / float64(smsCount)
		}
	}

	return reports, nil
}

func (r *Repository) GetTransferReports(startDate, endDate string, page, perPage int) ([]models.WalletTransaction, int64, error) {
	var transactions []models.WalletTransaction
	var total int64

	query := r.db.Model(&models.WalletTransaction{}).Where("type = 'transfer'")

	if startDate != "" {
		start, err := time.Parse("2006-01-02", startDate)
		if err == nil {
			query = query.Where("created_at >= ?", start)
		}
	}
	if endDate != "" {
		end, err := time.Parse("2006-01-02", endDate)
		if err == nil {
			query = query.Where("created_at <= ?", end.Add(24*time.Hour))
		}
	}

	query.Count(&total)

	offset := (page - 1) * perPage
	err := query.Order("created_at DESC").Offset(offset).Limit(perPage).Find(&transactions).Error

	return transactions, total, err
}

func (r *Repository) GetOverviewReport() (*OverviewReport, error) {
	var report OverviewReport

	r.db.Model(&models.User{}).Where("deleted_at IS NULL").Count(&report.TotalAccounts)
	r.db.Model(&models.User{}).Where("deleted_at IS NULL AND is_active = ?", true).Count(&report.ActiveAccounts)
	r.db.Model(&models.SMSMessage{}).Count(&report.TotalSMS)
	r.db.Model(&models.SMSMessage{}).Where("status IN ?", []string{"SENT", "DELIVERED"}).Count(&report.TotalDelivered)
	r.db.Model(&models.SMSMessage{}).Where("status = ?", "FAILED").Count(&report.TotalFailed)

	r.db.Model(&models.SMSMessage{}).
		Where("status IN ?", []string{"SENT", "DELIVERED"}).
		Select("COALESCE(SUM(cost), 0)").
		Scan(&report.TotalRevenue)

	r.db.Model(&models.Contact{}).Where("deleted_at IS NULL").Count(&report.TotalContacts)

	if report.TotalSMS > 0 {
		report.DeliveryRate = float64(report.TotalDelivered) / float64(report.TotalSMS) * 100
	}

	return &report, nil
}
