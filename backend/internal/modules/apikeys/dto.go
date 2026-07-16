package apikeys

import "time"

type CreateAPIKeyRequest struct {
	Name        string `json:"name" binding:"required"`
	Permissions string `json:"permissions"`
	IPWhitelist string `json:"ip_whitelist"`
	ExpiresAt   *time.Time `json:"expires_at"`
}

type APIKeyResponse struct {
	ID          uint       `json:"id"`
	Name        string     `json:"name"`
	Key         string     `json:"key"`
	Permissions string     `json:"permissions"`
	IPWhitelist string     `json:"ip_whitelist"`
	IsActive    bool       `json:"is_active"`
	ExpiresAt   *time.Time `json:"expires_at"`
	LastUsedAt  *time.Time `json:"last_used_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

type APIKeyCreateResponse struct {
	ID          uint       `json:"id"`
	Name        string     `json:"name"`
	Key         string     `json:"key"`
	Secret      string     `json:"secret"`
	Permissions string     `json:"permissions"`
	ExpiresAt   *time.Time `json:"expires_at"`
	CreatedAt   time.Time  `json:"created_at"`
}
