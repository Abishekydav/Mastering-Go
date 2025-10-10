package auth

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"task/config"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var dummyToken string

func InitializeAuth() error {
	cfg = config.LoadConfig()
	if cfg == nil {
		return errors.New("failed to load config")
	}

	token, err := GenerateToken(cfg.AdminEmail, cfg.Role)
	if err != nil {
		return fmt.Errorf("failed to generate token: %w", err)
	}

	dummyToken = token
	log.Printf("Auth initialized - Email: %s, Role: %s", cfg.AdminEmail, cfg.Role)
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

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		err := InitializeAuth()
		if err != nil {
			log.Printf("Auth initialization failed: %v", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "auth initialization failed"})
			return
		}

		claims, err := ValidateToken(dummyToken)
		if err != nil {
			log.Printf("Token validation failed: %v", err)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}

		c.Set("email", claims.Email)
		c.Set("role", claims.Role)
		if cfg.AdminEmail == claims.Email && cfg.Role == claims.Role {
			log.Printf("Auth successful - Email: %s, Role: %s", claims.Email, claims.Role)
			c.Next()
		} else {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		}

	}
}