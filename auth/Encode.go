package auth

import (
	"errors"
	"task/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var cfg *config.Config

type Claims struct {
	Email string `json:"email"`
	Role  string `json:"role"`
	jwt.RegisteredClaims
}


func GenerateToken(email string, role string) (string, error) {
	if cfg == nil {
		return "", errors.New("auth config not initialized")
	}

	claims := Claims{
		Email: email,
		Role:  role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "Message-api",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.JWTSecret))
}