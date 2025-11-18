package ds

import "github.com/golang-jwt/jwt/v5"

// JWTClaims структура для JWT токенов
type JWTClaims struct {
	jwt.RegisteredClaims
	UserID      uint `json:"user_id"`
	IsModerator bool `json:"is_moderator"`
}