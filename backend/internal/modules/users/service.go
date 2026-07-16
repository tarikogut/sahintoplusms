package users

import (
	"errors"

	"github.com/sahintoplusms/backend/internal/models"
	apperrors "github.com/sahintoplusms/backend/internal/pkg/errors"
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

func (s *Service) CreateUser(req CreateUserRequest, callerAccount *models.Account) (*models.User, error) {
	if callerAccount == nil {
		return nil, apperrors.ErrUnauthorized
	}

	if !isValidRoleAssignment(callerAccount.AccountType, req.Role) {
		return nil, apperrors.ErrInvalidHierarchy
	}

	existing, _ := s.repo.FindByEmail(req.Email)
	if existing != nil {
		return nil, apperrors.ErrAlreadyExists
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	targetAccountID := callerAccount.ID
	if req.AccountID != nil && *req.AccountID != 0 && callerAccount.AccountType == models.AccountTypeAnaBayi {
		targetAccountID = *req.AccountID
	}

	username := req.Username
	if username == "" {
		username = req.Email
	}

	user := &models.User{
		AccountID: targetAccountID,
		Email:     req.Email,
		Username:  username,
		Password:  string(hashedPassword),
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Phone:     req.Phone,
		Role:      req.Role,
		Status:    "active",
		IsActive:  true,
	}

	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

func isValidRoleAssignment(callerType models.AccountType, targetRole string) bool {
	switch callerType {
	case models.AccountTypeAnaBayi:
		return true
	case models.AccountTypeBayi:
		return targetRole == "BAYI" || targetRole == "MUSTERI"
	case models.AccountTypeMusteri:
		return targetRole == "MUSTERI"
	}
	return false
}

func (s *Service) GetUser(id uint) (*models.User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return user, nil
}

func (s *Service) ListUsers(page, limit int, search string, accountID uint) ([]models.User, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	return s.repo.List(page, limit, search, accountID)
}

func (s *Service) UpdateUser(id uint, req UpdateUserRequest, callerAccount *models.Account) (*models.User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}

	if callerAccount != nil && callerAccount.ID == user.AccountID && req.Role != "" && req.Role != user.Role {
		return nil, apperrors.ErrCannotChangeOwnRole
	}

	if req.Email != "" && req.Email != user.Email {
		existing, _ := s.repo.FindByEmail(req.Email)
		if existing != nil {
			return nil, apperrors.ErrAlreadyExists
		}
		user.Email = req.Email
	}
	if req.FirstName != "" {
		user.FirstName = req.FirstName
	}
	if req.LastName != "" {
		user.LastName = req.LastName
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.Role != "" {
		user.Role = req.Role
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	if err := s.repo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *Service) DeleteUser(id uint, callerAccount *models.Account) error {
	user, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperrors.ErrNotFound
		}
		return err
	}

	if callerAccount != nil && callerAccount.ID == user.AccountID {
		return apperrors.ErrCannotDeleteSelf
	}

	return s.repo.Delete(id)
}

func (s *Service) AssignRole(id uint, req AssignRoleRequest, callerAccount *models.Account) (*models.User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}

	if callerAccount != nil && callerAccount.ID == user.AccountID {
		return nil, apperrors.ErrCannotChangeOwnRole
	}

	if callerAccount != nil && !isValidRoleAssignment(callerAccount.AccountType, req.Role) {
		return nil, apperrors.ErrInvalidHierarchy
	}

	user.Role = req.Role
	if err := s.repo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *Service) UpdatePassword(id uint, newPassword string, callerAccount *models.Account) error {
	user, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperrors.ErrNotFound
		}
		return err
	}

	if callerAccount != nil && callerAccount.ID != user.AccountID {
		return apperrors.ErrForbidden
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return s.repo.UpdatePassword(id, string(hashedPassword))
}

func (s *Service) GetAccountByID(id uint) (*models.Account, error) {
	return s.repo.FindAccountByID(id)
}
