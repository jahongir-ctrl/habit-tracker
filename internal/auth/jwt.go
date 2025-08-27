package auth

import (
	"github.com/go-chi/jwtauth/v5"
	"time"
)

// JWTManager управляет токенами

type JWTManager struct {
	TokenAuth  *jwtauth.JWTAuth
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

// NewJWTManager создает новый менеджер JWT

func NewJWTManager(secret string, accessTTL, refreshTTL time.Duration) *JWTManager {
	return &JWTManager{
		TokenAuth:  jwtauth.New("HS256", []byte(secret), nil),
		AccessTTL:  accessTTL,
		RefreshTTL: refreshTTL,
	}
}
