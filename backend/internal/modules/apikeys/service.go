package apikeys

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/sahintoplusms/backend/internal/models"
	"github.com/sahintoplusms/backend/internal/pkg/errors"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Service struct {
	repo *Repository
	db   *gorm.DB
}

func NewService(repo *Repository, db *gorm.DB) *Service {
	return &Service{repo: repo, db: db}
}

func (s *Service) CreateAPIKey(accountID uint, req CreateAPIKeyRequest) (*APIKeyCreateResponse, error) {
	key, err := generateRandomKey(32)
	if err != nil {
		return nil, err
	}

	secret, err := generateRandomKey(32)
	if err != nil {
		return nil, err
	}

	hashedSecret, err := bcrypt.GenerateFromPassword([]byte(secret), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	apiKey := models.APIKey{
		AccountID:   accountID,
		Name:        req.Name,
		Key:         key,
		Secret:      string(hashedSecret),
		Permissions: req.Permissions,
		IPWhitelist: req.IPWhitelist,
		IsActive:    true,
		ExpiresAt:   req.ExpiresAt,
	}

	if err := s.repo.CreateAPIKey(&apiKey); err != nil {
		return nil, err
	}

	return &APIKeyCreateResponse{
		ID:          apiKey.ID,
		Name:        apiKey.Name,
		Key:         apiKey.Key,
		Secret:      secret,
		Permissions: apiKey.Permissions,
		ExpiresAt:   apiKey.ExpiresAt,
		CreatedAt:   apiKey.CreatedAt,
	}, nil
}

func (s *Service) GetAPIKey(accountID, keyID uint) (*APIKeyResponse, error) {
	key, err := s.repo.FindAPIKeyByID(keyID)
	if err != nil {
		return nil, errors.ErrNotFound
	}
	if key.AccountID != accountID {
		return nil, errors.ErrNotFound
	}

	return &APIKeyResponse{
		ID:          key.ID,
		Name:        key.Name,
		Key:         key.Key,
		Permissions: key.Permissions,
		IPWhitelist: key.IPWhitelist,
		IsActive:    key.IsActive,
		ExpiresAt:   key.ExpiresAt,
		LastUsedAt:  key.LastUsedAt,
		CreatedAt:   key.CreatedAt,
	}, nil
}

func (s *Service) ListAPIKeys(accountID uint, page, perPage int) ([]APIKeyResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	keys, total, err := s.repo.ListAPIKeys(accountID, page, perPage)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]APIKeyResponse, len(keys))
	for i, key := range keys {
		responses[i] = APIKeyResponse{
			ID:          key.ID,
			Name:        key.Name,
			Key:         key.Key,
			Permissions: key.Permissions,
			IPWhitelist: key.IPWhitelist,
			IsActive:    key.IsActive,
			ExpiresAt:   key.ExpiresAt,
			LastUsedAt:  key.LastUsedAt,
			CreatedAt:   key.CreatedAt,
		}
	}

	return responses, total, nil
}

func (s *Service) ToggleAPIKey(accountID, keyID uint) error {
	key, err := s.repo.FindAPIKeyByID(keyID)
	if err != nil {
		return errors.ErrNotFound
	}
	if key.AccountID != accountID {
		return errors.ErrNotFound
	}

	key.IsActive = !key.IsActive
	return s.repo.UpdateAPIKey(key)
}

func (s *Service) DeleteAPIKey(accountID, keyID uint) error {
	key, err := s.repo.FindAPIKeyByID(keyID)
	if err != nil {
		return errors.ErrNotFound
	}
	if key.AccountID != accountID {
		return errors.ErrNotFound
	}
	return s.repo.DeleteAPIKey(keyID)
}

func (s *Service) ValidateAPIKey(keyStr, secretStr string) (*models.APIKey, error) {
	key, err := s.repo.FindAPIKeyByKey(keyStr)
	if err != nil {
		return nil, errors.ErrAPIKeyInvalid
	}

	if key.ExpiresAt != nil && key.ExpiresAt.Before(time.Now()) {
		return nil, errors.ErrAPIKeyExpired
	}

	if err := bcrypt.CompareHashAndPassword([]byte(key.Secret), []byte(secretStr)); err != nil {
		return nil, errors.ErrAPIKeyInvalid
	}

	s.repo.UpdateLastUsed(key.ID)

	return key, nil
}

func generateRandomKey(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
