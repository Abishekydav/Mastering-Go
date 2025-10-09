package auth

import (
	"errors"
	"task/config"
	"time"
	//"log"
	"github.com/golang-jwt/jwt/v5"
)

var cfg *config.Config

type Claims struct {
	Email string `json:"email"`
	jwt.RegisteredClaims
}

func Init(c *config.Config) {
	cfg = c
}

func GenerateToken(email string) (string, error) {
	if cfg == nil {
		return "", errors.New("auth config not initialized")
	}

	claims := Claims{
		Email: email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "task-api",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	//log.Println("MYtoken:",token)
	return token.SignedString([]byte(cfg.JWTSecret))
}

func GenerateAdminToken() (string, error) {
	if cfg == nil {
		return "", errors.New("auth config not initialized")
	}
	return GenerateToken(cfg.AdminEmail)
}