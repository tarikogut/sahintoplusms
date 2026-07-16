package sms

import (
	"fmt"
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

func (r *Repository) CreateMessage(msg *models.SMSMessage) error {
	return r.db.Create(msg).Error
}

func (r *Repository) CreateBatch(batch *models.SMSBatch) error {
	return r.db.Create(batch).Error
}

func (r *Repository) FindMessageByID(id uint) (*models.SMSMessage, error) {
	var msg models.SMSMessage
	err := r.db.First(&msg, id).Error
	if err != nil {
		return nil, err
	}
	return &msg, nil
}

func (r *Repository) FindBatchByID(id uint) (*models.SMSBatch, error) {
	var batch models.SMSBatch
	err := r.db.First(&batch, id).Error
	if err != nil {
		return nil, err
	}
	return &batch, nil
}

func (r *Repository) ListMessages(accountID uint, filter MessageListFilter) ([]models.SMSMessage, int64, error) {
	var messages []models.SMSMessage
	var total int64

	query := r.db.Model(&models.SMSMessage{}).Where("account_id = ?", accountID)

	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Recipient != "" {
		query = query.Where("recipient ILIKE ?", "%"+filter.Recipient+"%")
	}
	if filter.StartDate != "" {
		startDate, err := time.Parse("2006-01-02", filter.StartDate)
		if err == nil {
			query = query.Where("created_at >= ?", startDate)
		}
	}
	if filter.EndDate != "" {
		endDate, err := time.Parse("2006-01-02", filter.EndDate)
		if err == nil {
			query = query.Where("created_at <= ?", endDate.Add(24*time.Hour-time.Second))
		}
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (filter.Page - 1) * filter.PerPage
	if err := query.Order("created_at DESC").Offset(offset).Limit(filter.PerPage).Find(&messages).Error; err != nil {
		return nil, 0, err
	}

	return messages, total, nil
}

func (r *Repository) ListBatches(accountID uint, page, perPage int) ([]models.SMSBatch, int64, error) {
	var batches []models.SMSBatch
	var total int64

	query := r.db.Model(&models.SMSBatch{}).Where("account_id = ?", accountID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	if err := query.Order("created_at DESC").Offset(offset).Limit(perPage).Find(&batches).Error; err != nil {
		return nil, 0, err
	}

	return batches, total, nil
}

func (r *Repository) UpdateMessageStatus(id uint, status models.SMSStatus, providerMsgID string, errMsg string) error {
	updates := map[string]interface{}{
		"status": status,
	}

	now := time.Now()
	switch status {
	case models.SMSStatusSent:
		updates["sent_at"] = now
	case models.SMSStatusDelivered:
		updates["delivered_at"] = now
	case models.SMSStatusFailed:
		updates["failed_at"] = now
		updates["error_message"] = errMsg
	}

	if providerMsgID != "" {
		updates["provider_msg_id"] = providerMsgID
	}

	return r.db.Model(&models.SMSMessage{}).Where("id = ?", id).Updates(updates).Error
}

func (r *Repository) UpdateBatchCounts(batchID uint) error {
	var batch models.SMSBatch
	if err := r.db.First(&batch, batchID).Error; err != nil {
		return err
	}

	var total, sent, delivered, failed, pending int64
	r.db.Model(&models.SMSMessage{}).Where("batch_id = ?", batchID).Count(&total)
	r.db.Model(&models.SMSMessage{}).Where("batch_id = ? AND status = ?", batchID, models.SMSStatusSent).Count(&sent)
	r.db.Model(&models.SMSMessage{}).Where("batch_id = ? AND status = ?", batchID, models.SMSStatusDelivered).Count(&delivered)
	r.db.Model(&models.SMSMessage{}).Where("batch_id = ? AND status = ?", batchID, models.SMSStatusFailed).Count(&failed)
	r.db.Model(&models.SMSMessage{}).Where("batch_id = ? AND status IN (?)", batchID, []models.SMSStatus{models.SMSStatusPending, models.SMSStatusQueued, models.SMSStatusScheduled}).Count(&pending)

	batch.TotalCount = int(total)
	batch.SentCount = int(sent)
	batch.DeliveredCount = int(delivered)
	batch.FailedCount = int(failed)
	batch.PendingCount = int(pending)

	if pending == 0 && failed == 0 && sent+delivered == total {
		batch.Status = "COMPLETED"
		completedAt := time.Now()
		batch.CompletedAt = &completedAt
	} else if pending == 0 && failed > 0 {
		batch.Status = "PARTIAL"
	}

	var totalCost float64
	r.db.Model(&models.SMSMessage{}).Where("batch_id = ?", batchID).Select("COALESCE(SUM(cost), 0)").Scan(&totalCost)
	batch.TotalCost = totalCost

	return r.db.Save(&batch).Error
}

func (r *Repository) GetPendingMessages(limit int) ([]models.SMSMessage, error) {
	var messages []models.SMSMessage
	err := r.db.Where("status IN ?", []models.SMSStatus{models.SMSStatusPending, models.SMSStatusQueued}).
		Order("created_at ASC").
		Limit(limit).
		Find(&messages).Error
	return messages, err
}

func (r *Repository) GetScheduledMessages() ([]models.SMSMessage, error) {
	var messages []models.SMSMessage
	now := time.Now()
	err := r.db.Where("status = ? AND scheduled_at <= ?", models.SMSStatusScheduled, now).
		Order("scheduled_at ASC").
		Find(&messages).Error
	return messages, err
}

func (r *Repository) GetRetryableMessages(limit int) ([]models.SMSMessage, error) {
	var messages []models.SMSMessage
	err := r.db.Where("status = ? AND retry_count < max_retries", models.SMSStatusFailed).
		Order("created_at ASC").
		Limit(limit).
		Find(&messages).Error
	return messages, err
}

func (r *Repository) GetDeliveryReports(messageID uint) ([]models.SMSMessage, error) {
	var messages []models.SMSMessage
	err := r.db.Where("id = ?", messageID).Find(&messages).Error
	return messages, err
}

func (r *Repository) GetDailyStats(accountID uint, date string) (map[string]int64, float64, error) {
	startDate, err := time.Parse("2006-01-02", date)
	if err != nil {
		return nil, 0, fmt.Errorf("invalid date format: %w", err)
	}
	endDate := startDate.Add(24 * time.Hour)

	stats := make(map[string]int64)
	var totalCost float64

	r.db.Model(&models.SMSMessage{}).
		Where("account_id = ? AND created_at >= ? AND created_at < ?", accountID, startDate, endDate).
		Select("status, COUNT(*) as count").
		Group("status").
		Scan(&stats)

	r.db.Model(&models.SMSMessage{}).
		Where("account_id = ? AND created_at >= ? AND created_at < ?", accountID, startDate, endDate).
		Select("COALESCE(SUM(cost), 0)").
		Scan(&totalCost)

	return stats, totalCost, nil
}

func (r *Repository) GetMonthlyStats(accountID uint, year, month int) ([]DailyStats, error) {
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	endDate := startDate.AddDate(0, 1, 0)

	type dailyResult struct {
		Date      string
		Status    string
		Count     int64
		Cost      float64
	}

	var results []dailyResult
	err := r.db.Model(&models.SMSMessage{}).
		Select("TO_CHAR(created_at, 'YYYY-MM-DD') as date, status, COUNT(*) as count, COALESCE(SUM(cost), 0) as cost").
		Where("account_id = ? AND created_at >= ? AND created_at < ?", accountID, startDate, endDate).
		Group("date, status").
		Order("date ASC").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	dailyMap := make(map[string]*DailyStats)
	for _, r := range results {
		if _, ok := dailyMap[r.Date]; !ok {
			dailyMap[r.Date] = &DailyStats{Date: r.Date}
		}
		d := dailyMap[r.Date]
		switch r.Status {
		case string(models.SMSStatusSent):
			d.Sent = r.Count
		case string(models.SMSStatusDelivered):
			d.Delivered = r.Count
		case string(models.SMSStatusFailed):
			d.Failed = r.Count
		case string(models.SMSStatusPending), string(models.SMSStatusQueued), string(models.SMSStatusScheduled):
			d.Pending += r.Count
		}
		d.Cost += r.Cost
	}

	var days []DailyStats
	for _, d := range dailyMap {
		days = append(days, *d)
	}

	return days, nil
}

func (r *Repository) CancelScheduled(messageID, accountID uint) error {
	result := r.db.Model(&models.SMSMessage{}).
		Where("id = ? AND account_id = ? AND status = ?", messageID, accountID, models.SMSStatusScheduled).
		Update("status", models.SMSStatusCancelled)

	if result.RowsAffected == 0 {
		return fmt.Errorf("message not found or cannot be cancelled")
	}
	return result.Error
}

func (r *Repository) GetMessagesByBatchID(batchID uint) ([]models.SMSMessage, error) {
	var messages []models.SMSMessage
	err := r.db.Where("batch_id = ?", batchID).Find(&messages).Error
	return messages, err
}

func (r *Repository) GetAccountStats(accountID uint) (*StatsResponse, error) {
	var stats StatsResponse
	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)

	query := r.db.Model(&models.SMSMessage{}).Where("account_id = ? AND created_at >= ?", accountID, startOfMonth)

	query.Select("COUNT(CASE WHEN status IN ('SENT', 'DELIVERED') THEN 1 END)").Scan(&stats.TotalSent)
	query.Select("COUNT(CASE WHEN status = 'DELIVERED' THEN 1 END)").Scan(&stats.TotalDelivered)
	query.Select("COUNT(CASE WHEN status = 'FAILED' THEN 1 END)").Scan(&stats.TotalFailed)
	query.Select("COUNT(CASE WHEN status IN ('PENDING', 'QUEUED', 'SCHEDULED') THEN 1 END)").Scan(&stats.TotalPending)
	query.Select("COALESCE(SUM(CASE WHEN status IN ('SENT', 'DELIVERED') THEN cost ELSE 0 END), 0)").Scan(&stats.TotalCost)

	if stats.TotalSent > 0 {
		stats.DeliveryRate = float64(stats.TotalDelivered) / float64(stats.TotalSent) * 100
	}

	return &stats, nil
}

func (r *Repository) GetMessagesByStatus(status models.SMSStatus, limit int) ([]models.SMSMessage, error) {
	var messages []models.SMSMessage
	err := r.db.Where("status = ?", status).Order("created_at ASC").Limit(limit).Find(&messages).Error
	return messages, err
}

func (r *Repository) IncrementRetryCount(id uint) error {
	return r.db.Model(&models.SMSMessage{}).Where("id = ?", id).UpdateColumn("retry_count", gorm.Expr("retry_count + 1")).Error
}

func (r *Repository) GetProviderByID(id uint) (*models.Provider, error) {
	var provider models.Provider
	err := r.db.First(&provider, id).Error
	if err != nil {
		return nil, err
	}
	return &provider, nil
}

func (r *Repository) GetActiveProvider() (*models.Provider, error) {
	var provider models.Provider
	err := r.db.Where("is_active = ?", true).Order("priority DESC").First(&provider).Error
	if err != nil {
		return nil, err
	}
	return &provider, nil
}

func (r *Repository) FindSenderID(accountID uint, name string) (*models.SenderID, error) {
	var senderID models.SenderID
	err := r.db.Where("account_id = ? AND name = ? AND status = ?", accountID, name, models.SenderIDStatusApproved).First(&senderID).Error
	if err != nil {
		return nil, err
	}
	return &senderID, nil
}

func (r *Repository) FindTemplateByID(accountID, templateID uint) (*models.SMSTemplate, error) {
	var template models.SMSTemplate
	err := r.db.Where("id = ? AND account_id = ?", templateID, accountID).First(&template).Error
	if err != nil {
		return nil, err
	}
	return &template, nil
}

func (r *Repository) GetWalletByUserID(userID uint) (*models.Wallet, error) {
	var wallet models.Wallet
	err := r.db.Where("user_id = ?", userID).First(&wallet).Error
	if err != nil {
		return nil, err
	}
	return &wallet, nil
}

func (r *Repository) DeductWalletBalance(walletID uint, amount float64) error {
	result := r.db.Model(&models.Wallet{}).Where("id = ? AND balance >= ?", walletID, amount).
		Update("balance", gorm.Expr("balance - ?", amount))
	if result.RowsAffected == 0 {
		return fmt.Errorf("insufficient balance")
	}
	return result.Error
}

func (r *Repository) CreateWalletTransaction(tx *models.WalletTransaction) error {
	return r.db.Create(tx).Error
}

func (r *Repository) FindRouteByPrefix(prefix string) (*models.SMSRoute, error) {
	var route models.SMSRoute
	err := r.db.Where("prefix = ? AND is_active = ?", prefix, true).Order("priority ASC").First(&route).Error
	if err != nil {
		return nil, err
	}
	return &route, nil
}

func (r *Repository) FindDefaultRoute() (*models.SMSRoute, error) {
	var route models.SMSRoute
	err := r.db.Where("is_active = ? AND prefix = ?", true, "*").First(&route).Error
	if err != nil {
		return nil, err
	}
	return &route, nil
}

func (r *Repository) GetActiveRouteForPhone(phone string) (*models.SMSRoute, error) {
	prefix := phone
	if len(prefix) > 4 {
		prefix = prefix[:4]
	}

	for i := len(prefix); i >= 3; i-- {
		route, err := r.FindRouteByPrefix(prefix[:i])
		if err == nil {
			return route, nil
		}
	}

	return r.FindDefaultRoute()
}
