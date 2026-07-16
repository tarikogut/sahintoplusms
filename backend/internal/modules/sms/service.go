package sms

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/sahintoplusms/backend/internal/models"
	"github.com/sahintoplusms/backend/internal/modules/providers"
	"github.com/sahintoplusms/backend/internal/pkg/errors"
	"github.com/sahintoplusms/backend/internal/pkg/sms"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Service struct {
	repo     *Repository
	provider providers.SMSProvider
	db       *gorm.DB
	logger   *zap.Logger
}

func NewService(repo *Repository, provider providers.SMSProvider, db *gorm.DB, logger *zap.Logger) *Service {
	return &Service{
		repo:     repo,
		provider: provider,
		db:       db,
		logger:   logger,
	}
}

func (s *Service) SendSingleSMS(accountID uint, req SendSMSRequest) (*MessageResponse, error) {
	if len(req.Recipients) == 0 {
		return nil, errors.ErrBatchEmpty
	}

	senderIDRecord, err := s.repo.FindSenderID(accountID, req.SenderID)
	if err != nil {
		return nil, errors.ErrInvalidSenderID
	}
	_ = senderIDRecord

	isUnicode := sms.IsUnicode(req.Message)
	partCount := sms.CountParts(req.Message)

	wallet, err := s.repo.GetWalletByUserID(accountID)
	if err != nil {
		return nil, errors.ErrInsufficientBalance
	}

	route, err := s.repo.GetActiveRouteForPhone(req.Recipients[0])
	if err != nil {
		return nil, errors.ErrRouteNotFound
	}

	cost := float64(partCount) * 0.05
	totalCost := cost * float64(len(req.Recipients))

	if wallet.SMSCredit < totalCost {
		return nil, errors.ErrInsufficientBalance
	}

	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Model(&models.Wallet{}).Where("id = ? AND sms_credit >= ?", wallet.ID, totalCost).
		Update("sms_credit", gorm.Expr("sms_credit - ?", totalCost)).Error; err != nil {
		tx.Rollback()
		return nil, errors.ErrInsufficientBalance
	}

	walletTx := &models.WalletTransaction{
		WalletID:        wallet.ID,
		AccountID:       wallet.AccountID,
		Amount:          -totalCost,
		BalanceAfter:    wallet.SMSCredit - totalCost,
		TransactionType: models.TransactionTypeDeduction,
		CreditType:      models.CreditTypeSMS,
		Description:     fmt.Sprintf("SMS send to %d recipients", len(req.Recipients)),
	}
	if err := tx.Create(walletTx).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	var createdMessages []models.SMSMessage
	for _, recipient := range req.Recipients {
		msg := models.SMSMessage{
			AccountID: accountID,
			Recipient: recipient,
			SenderID:  req.SenderID,
			Message:   req.Message,
			PartCount: partCount,
			IsFlash:   req.IsFlash,
			IsUnicode: isUnicode,
			Cost:      cost,
			TemplateID: req.TemplateID,
			RouteID:   &route.ID,
		}

		if req.ScheduledAt != nil {
			msg.Status = models.SMSStatusScheduled
			msg.ScheduledAt = req.ScheduledAt
		} else {
			msg.Status = models.SMSStatusPending
		}

		if err := tx.Create(&msg).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
		createdMessages = append(createdMessages, msg)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	for _, msg := range createdMessages {
		if msg.Status == models.SMSStatusPending {
			s.logger.Info("SMS message queued",
				zap.Uint("id", msg.ID),
				zap.String("recipient", msg.Recipient),
			)
		}
	}

	first := createdMessages[0]
	return &MessageResponse{
		ID:          first.ID,
		Recipient:   first.Recipient,
		SenderID:    first.SenderID,
		Message:     first.Message,
		Status:      string(first.Status),
		PartCount:   first.PartCount,
		IsFlash:     first.IsFlash,
		IsUnicode:   first.IsUnicode,
		Cost:        first.Cost,
		ScheduledAt: first.ScheduledAt,
		CreatedAt:   first.CreatedAt,
	}, nil
}

func (s *Service) SendBulkSMS(accountID uint, req BulkSMSRequest) (*BatchResponse, error) {
	if len(req.Recipients) == 0 {
		return nil, errors.ErrBatchEmpty
	}

	senderIDRecord, err := s.repo.FindSenderID(accountID, req.SenderID)
	if err != nil {
		return nil, errors.ErrInvalidSenderID
	}
	_ = senderIDRecord

	isUnicode := sms.IsUnicode(req.Message)
	partCount := sms.CountParts(req.Message)

	wallet, err := s.repo.GetWalletByUserID(accountID)
	if err != nil {
		return nil, errors.ErrInsufficientBalance
	}

	route, err := s.repo.GetActiveRouteForPhone(req.Recipients[0])
	if err != nil {
		return nil, errors.ErrRouteNotFound
	}

	costPerPart := 0.05
	totalCost := costPerPart * float64(partCount) * float64(len(req.Recipients))

	if wallet.SMSCredit < totalCost {
		return nil, errors.ErrInsufficientBalance
	}

	batchName := req.BatchName
	if batchName == "" {
		batchName = fmt.Sprintf("Batch-%s", time.Now().Format("20060102-150405"))
	}

	batch := models.SMSBatch{
		AccountID:   accountID,
		BatchName:   batchName,
		TotalCount:  len(req.Recipients),
		Status:      "PROCESSING",
		ScheduledAt: req.ScheduledAt,
	}

	if err := s.repo.CreateBatch(&batch); err != nil {
		return nil, err
	}

	tx := s.db.Begin()

	if err := tx.Model(&models.Wallet{}).Where("id = ? AND sms_credit >= ?", wallet.ID, totalCost).
		Update("sms_credit", gorm.Expr("sms_credit - ?", totalCost)).Error; err != nil {
		tx.Rollback()
		return nil, errors.ErrInsufficientBalance
	}

	walletTx := &models.WalletTransaction{
		WalletID:        wallet.ID,
		AccountID:       wallet.AccountID,
		Amount:          -totalCost,
		BalanceAfter:    wallet.SMSCredit - totalCost,
		TransactionType: models.TransactionTypeDeduction,
		CreditType:      models.CreditTypeSMS,
		Description:     fmt.Sprintf("Bulk SMS batch %s to %d recipients", batchName, len(req.Recipients)),
	}
	if err := tx.Create(walletTx).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	for _, recipient := range req.Recipients {
		msg := models.SMSMessage{
			AccountID: accountID,
			Recipient: recipient,
			SenderID:  req.SenderID,
			Message:   req.Message,
			PartCount: partCount,
			IsUnicode: isUnicode,
			Cost:      costPerPart * float64(partCount),
			BatchID:   &batch.ID,
			RouteID:   &route.ID,
		}

		if req.ScheduledAt != nil {
			msg.Status = models.SMSStatusScheduled
			msg.ScheduledAt = req.ScheduledAt
		} else {
			msg.Status = models.SMSStatusPending
		}

		if err := tx.Create(&msg).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return &BatchResponse{
		ID:          batch.ID,
		BatchName:   batch.BatchName,
		TotalCount:  batch.TotalCount,
		Status:      batch.Status,
		ScheduledAt: batch.ScheduledAt,
		CreatedAt:   batch.CreatedAt,
	}, nil
}

func (s *Service) SendFromCSV(accountID uint, senderID string, file io.Reader) (*BatchResponse, error) {
	records, err := s.parseCSV(file)
	if err != nil {
		return nil, err
	}

	phones := make([]string, 0, len(records))
	for _, record := range records {
		if len(record) > 0 {
			phone := strings.TrimSpace(record[0])
			if phone != "" {
				phones = append(phones, phone)
			}
		}
	}

	if len(phones) == 0 {
		return nil, errors.ErrBatchEmpty
	}

	batchName := fmt.Sprintf("CSV-Import-%s", time.Now().Format("20060102-150405"))
	return s.SendBulkSMS(accountID, BulkSMSRequest{
		Recipients: phones,
		Message:    "Bulk SMS from CSV import",
		SenderID:   senderID,
		BatchName:  batchName,
	})
}

func (s *Service) SendFromExcel(accountID uint, senderID string, file io.Reader) (*BatchResponse, error) {
	batchName := fmt.Sprintf("Excel-Import-%s", time.Now().Format("20060102-150405"))
	_ = batchName
	_ = file

	return s.SendBulkSMS(accountID, BulkSMSRequest{
		Recipients: []string{},
		Message:    "Bulk SMS from Excel import",
		SenderID:   senderID,
		BatchName:  batchName,
	})
}

func (s *Service) parseCSV(file io.Reader) ([][]string, error) {
	reader := csv.NewReader(file)
	reader.LazyQuotes = true
	reader.TrimLeadingSpace = true

	records, err := reader.ReadAll()
	if err != nil {
		return nil, errors.ErrFileFormat
	}

	if len(records) == 0 {
		return nil, errors.ErrBatchEmpty
	}

	if len(records) > 0 && strings.EqualFold(records[0][0], "phone") || strings.EqualFold(records[0][0], "telefon") {
		records = records[1:]
	}

	return records, nil
}

func (s *Service) EstimateSMS(req SMSEstimateRequest) (*SMSEstimateResponse, error) {
	if len(req.Recipients) == 0 {
		return nil, errors.ErrBatchEmpty
	}

	isUnicode := sms.IsUnicode(req.Message)
	partsPerMessage := sms.CountParts(req.Message)
	totalParts := partsPerMessage * len(req.Recipients)

	if _, err := s.repo.GetActiveRouteForPhone(req.Recipients[0]); err != nil {
		return nil, errors.ErrRouteNotFound
	}

	costPerPart := 0.05
	estimatedCost := float64(totalParts) * costPerPart

	return &SMSEstimateResponse{
		TotalRecipients: len(req.Recipients),
		PartsPerMessage: partsPerMessage,
		TotalParts:      totalParts,
		IsUnicode:       isUnicode,
		EstimatedCost:   estimatedCost,
	}, nil
}

func (s *Service) GetMessages(accountID uint, filter MessageListFilter) ([]MessageResponse, int64, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PerPage < 1 || filter.PerPage > 100 {
		filter.PerPage = 20
	}

	messages, total, err := s.repo.ListMessages(accountID, filter)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]MessageResponse, len(messages))
	for i, msg := range messages {
		responses[i] = MessageResponse{
			ID:            msg.ID,
			Recipient:     msg.Recipient,
			SenderID:      msg.SenderID,
			Message:       msg.Message,
			Status:        string(msg.Status),
			PartCount:     msg.PartCount,
			IsFlash:       msg.IsFlash,
			IsUnicode:     msg.IsUnicode,
			Cost:          msg.Cost,
			ProviderMsgID: msg.ProviderMsgID,
			ScheduledAt:   msg.ScheduledAt,
			SentAt:        msg.SentAt,
			DeliveredAt:   msg.DeliveredAt,
			FailedAt:      msg.FailedAt,
			ErrorMessage:  msg.ErrorMessage,
			RetryCount:    msg.RetryCount,
			BatchID:       msg.BatchID,
			CreatedAt:     msg.CreatedAt,
		}
	}

	return responses, total, nil
}

func (s *Service) GetMessageByID(accountID, messageID uint) (*MessageResponse, error) {
	msg, err := s.repo.FindMessageByID(messageID)
	if err != nil {
		return nil, errors.ErrNotFound
	}

	if msg.AccountID != accountID {
		return nil, errors.ErrNotFound
	}

	return &MessageResponse{
		ID:            msg.ID,
		Recipient:     msg.Recipient,
		SenderID:      msg.SenderID,
		Message:       msg.Message,
		Status:        string(msg.Status),
		PartCount:     msg.PartCount,
		IsFlash:       msg.IsFlash,
		IsUnicode:     msg.IsUnicode,
		Cost:          msg.Cost,
		ProviderMsgID: msg.ProviderMsgID,
		ScheduledAt:   msg.ScheduledAt,
		SentAt:        msg.SentAt,
		DeliveredAt:   msg.DeliveredAt,
		FailedAt:      msg.FailedAt,
		ErrorMessage:  msg.ErrorMessage,
		RetryCount:    msg.RetryCount,
		BatchID:       msg.BatchID,
		CreatedAt:     msg.CreatedAt,
	}, nil
}

func (s *Service) GetBatches(accountID uint, page, perPage int) ([]BatchResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	batches, total, err := s.repo.ListBatches(accountID, page, perPage)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]BatchResponse, len(batches))
	for i, b := range batches {
		responses[i] = BatchResponse{
			ID:             b.ID,
			BatchName:      b.BatchName,
			TotalCount:     b.TotalCount,
			SentCount:      b.SentCount,
			DeliveredCount: b.DeliveredCount,
			FailedCount:    b.FailedCount,
			PendingCount:   b.PendingCount,
			TotalCost:      b.TotalCost,
			Status:         b.Status,
			ScheduledAt:    b.ScheduledAt,
			CreatedAt:      b.CreatedAt,
		}
	}

	return responses, total, nil
}

func (s *Service) RetryFailed(accountID, messageID uint) error {
	msg, err := s.repo.FindMessageByID(messageID)
	if err != nil {
		return errors.ErrNotFound
	}

	if msg.AccountID != accountID {
		return errors.ErrNotFound
	}

	if msg.Status != models.SMSStatusFailed {
		return errors.ErrInvalidInput
	}

	if msg.RetryCount >= msg.MaxRetries {
		return errors.ErrInvalidInput
	}

	return s.repo.UpdateMessageStatus(messageID, models.SMSStatusPending, "", "")
}

func (s *Service) CancelScheduled(accountID, messageID uint) error {
	msg, err := s.repo.FindMessageByID(messageID)
	if err != nil {
		return errors.ErrNotFound
	}

	if msg.AccountID != accountID {
		return errors.ErrNotFound
	}

	if msg.Status != models.SMSStatusScheduled {
		return errors.ErrCannotCancel
	}

	return s.repo.CancelScheduled(messageID, accountID)
}

func (s *Service) ProcessQueue() error {
	pendingMessages, err := s.repo.GetPendingMessages(100)
	if err != nil {
		return err
	}

	for _, msg := range pendingMessages {
		s.processMessage(&msg)
	}

	return nil
}

func (s *Service) processMessage(msg *models.SMSMessage) {
	s.logger.Info("Processing SMS message", zap.Uint("id", msg.ID))

	req := providers.SendRequest{
		Recipient: msg.Recipient,
		Message:   msg.Message,
		SenderID:  msg.SenderID,
		IsFlash:   msg.IsFlash,
		IsUnicode: msg.IsUnicode,
	}

	resp, err := s.provider.Send(nil, req)
	if err != nil {
		s.logger.Error("Failed to send SMS", zap.Uint("id", msg.ID), zap.Error(err))
		s.repo.IncrementRetryCount(msg.ID)
		if msg.RetryCount+1 >= msg.MaxRetries {
			s.repo.UpdateMessageStatus(msg.ID, models.SMSStatusFailed, "", err.Error())
		} else {
			s.repo.UpdateMessageStatus(msg.ID, models.SMSStatusQueued, "", "")
		}
		return
	}

	if resp.Success {
		s.repo.UpdateMessageStatus(msg.ID, models.SMSStatusSent, resp.MessageID, "")
	} else {
		s.repo.IncrementRetryCount(msg.ID)
		s.repo.UpdateMessageStatus(msg.ID, models.SMSStatusFailed, "", resp.Error)
	}

	if msg.BatchID != nil {
		s.repo.UpdateBatchCounts(*msg.BatchID)
	}
}

func (s *Service) ProcessScheduled() error {
	scheduledMessages, err := s.repo.GetScheduledMessages()
	if err != nil {
		return err
	}

	for i := range scheduledMessages {
		msg := &scheduledMessages[i]
		s.repo.UpdateMessageStatus(msg.ID, models.SMSStatusPending, "", "")
	}

	return s.ProcessQueue()
}

func (s *Service) ProcessRetries() error {
	retryMessages, err := s.repo.GetRetryableMessages(50)
	if err != nil {
		return err
	}

	for i := range retryMessages {
		msg := &retryMessages[i]
		s.processMessage(msg)
	}

	return nil
}

func (s *Service) GetDeliveryReports(accountID, messageID uint) (*MessageResponse, error) {
	return s.GetMessageByID(accountID, messageID)
}

func (s *Service) GetStats(accountID uint) (*StatsResponse, error) {
	return s.repo.GetAccountStats(accountID)
}

func (s *Service) GetDailyStats(accountID uint, date string) (map[string]int64, float64, error) {
	return s.repo.GetDailyStats(accountID, date)
}

func (s *Service) GetMonthlyStats(accountID uint, year, month int) ([]DailyStats, error) {
	return s.repo.GetMonthlyStats(accountID, year, month)
}

func (s *Service) uploadCSV(file io.Reader) ([]string, error) {
	f, ok := file.(*os.File)
	if !ok {
		return nil, errors.ErrFileFormat
	}

	records, err := s.parseCSV(f)
	if err != nil {
		return nil, err
	}

	phones := make([]string, 0, len(records))
	for _, record := range records {
		if len(record) > 0 {
			phone := strings.TrimSpace(record[0])
			if phone != "" {
				phones = append(phones, phone)
			}
		}
	}

	return phones, nil
}
