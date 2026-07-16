package errors

import (
	"errors"
	"fmt"
	"net/http"
)

var (
	ErrNotFound              = errors.New("record not found")
	ErrAlreadyExists         = errors.New("record already exists")
	ErrInvalidInput          = errors.New("invalid input")
	ErrUnauthorized          = errors.New("unauthorized")
	ErrForbidden             = errors.New("forbidden")
	ErrInsufficientBalance   = errors.New("insufficient balance")
	ErrInsufficientCredits   = errors.New("insufficient credits")
	ErrProviderError         = errors.New("provider error")
	ErrRateLimit             = errors.New("rate limit exceeded")
	ErrInvalidSenderID       = errors.New("invalid sender ID")
	ErrInvalidPhone          = errors.New("invalid phone number")
	ErrMessageTooLong        = errors.New("message too long")
	ErrBatchEmpty            = errors.New("batch has no recipients")
	ErrTemplateNotFound      = errors.New("template not found")
	ErrProviderNotFound      = errors.New("provider not found")
	ErrRouteNotFound         = errors.New("route not found")
	ErrAPIKeyInvalid         = errors.New("invalid API key")
	ErrAPIKeyExpired         = errors.New("API key expired")
	ErrCannotCancel          = errors.New("message cannot be cancelled")
	ErrFileFormat            = errors.New("unsupported file format")
	ErrDuplicatePhone        = errors.New("duplicate phone number")
	ErrInvalidHierarchy      = errors.New("invalid account hierarchy")
	ErrCannotDeleteSelf      = errors.New("cannot delete self")
	ErrCannotChangeOwnRole   = errors.New("cannot change own role")
	ErrHasChildren           = errors.New("account has children and cannot be deleted")
	ErrPasswordRequired      = errors.New("password is required")
	ErrInvalidCreditType     = errors.New("invalid credit type, must be sms or red_sms")
	ErrInvalidAmount         = errors.New("amount must be positive")
	ErrInvalidPage           = errors.New("invalid page number")
	ErrInvalidLimit          = errors.New("invalid limit number")
	ErrSameAccount           = errors.New("cannot transfer to the same account")
	ErrParentOnly            = errors.New("only parent accounts can transfer to child accounts")
)

type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *AppError) Error() string {
	return fmt.Sprintf("code=%d message=%s", e.Code, e.Message)
}

func NewAppError(code int, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

func NotFound(message string) *AppError {
	if message == "" {
		message = "resource not found"
	}
	return NewAppError(http.StatusNotFound, message)
}

func BadRequest(message string) *AppError {
	if message == "" {
		message = "bad request"
	}
	return NewAppError(http.StatusBadRequest, message)
}

func Unauthorized(message string) *AppError {
	if message == "" {
		message = "unauthorized"
	}
	return NewAppError(http.StatusUnauthorized, message)
}

func Forbidden(message string) *AppError {
	if message == "" {
		message = "forbidden"
	}
	return NewAppError(http.StatusForbidden, message)
}

func Conflict(message string) *AppError {
	if message == "" {
		message = "conflict"
	}
	return NewAppError(http.StatusConflict, message)
}

func InternalServerError(message string) *AppError {
	if message == "" {
		message = "internal server error"
	}
	return NewAppError(http.StatusInternalServerError, message)
}

func TooManyRequests(message string) *AppError {
	if message == "" {
		message = "too many requests"
	}
	return NewAppError(http.StatusTooManyRequests, message)
}
