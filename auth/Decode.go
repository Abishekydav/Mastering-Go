package auth

import (
	"errors"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var dummyToken string

func InitializeDummyAuth() error {
	if cfg == nil {
		return errors.New("auth config not initialized")
	}

	token, err := GenerateToken(cfg.AdminEmail)
	if err != nil {
		return fmt.Errorf("failed to generate dummy auth token: %w", err)
	}

	dummyToken = token
	log.Printf("Dummy authentication initialized with email: %s", cfg.AdminEmail)
	return nil
}

func ValidateToken(tokenString string) (*Claims, error) {
	if cfg == nil {
		return nil, errors.New("auth config not initialized")
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(cfg.JWTSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

func SimpleAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, err := ValidateToken(dummyToken)
		if err != nil {
			log.Printf("Background auth validation failed: %v", err)
			c.Next()
			return
		}

		c.Set("email", claims.Email)
		c.Next()
	}
}