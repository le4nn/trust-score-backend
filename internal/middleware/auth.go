package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"trust-score-backend/internal/models"
	"trust-score-backend/internal/utils"
)

const (
	AuthorizationHeader = "Authorization"
	BearerPrefix       = "Bearer "
	UserContextKey     = "user"
)

type AuthMiddleware struct {
	jwtManager *utils.JWTManager
}

func NewAuthMiddleware(jwtManager *utils.JWTManager) *AuthMiddleware {
	return &AuthMiddleware{
		jwtManager: jwtManager,
	}
}

// JWT Authentication middleware
func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader(AuthorizationHeader)
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Error: "Authorization header is required",
			})
			c.Abort()
			return
		}

		if !strings.HasPrefix(authHeader, BearerPrefix) {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Error: "Invalid authorization header format",
			})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, BearerPrefix)
		claims, err := m.jwtManager.ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Error: "Invalid or expired token",
			})
			c.Abort()
			return
		}

		// Проверяем, что это access токен
		if claims.Type != "access" {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Error: "Invalid token type",
			})
			c.Abort()
			return
		}

		// Сохраняем информацию о пользователе в контексте
		c.Set(UserContextKey, claims)
		c.Next()
	}
}

// Optional auth middleware - не требует токен, но если он есть, валидирует его
func (m *AuthMiddleware) OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader(AuthorizationHeader)
		if authHeader == "" {
			c.Next()
			return
		}

		if strings.HasPrefix(authHeader, BearerPrefix) {
			tokenString := strings.TrimPrefix(authHeader, BearerPrefix)
			claims, err := m.jwtManager.ValidateToken(tokenString)
			if err == nil && claims.Type == "access" {
				c.Set(UserContextKey, claims)
			}
		}

		c.Next()
	}
}

// Получение текущего пользователя из контекста
func GetCurrentUser(c *gin.Context) (*models.JWTClaims, bool) {
	user, exists := c.Get(UserContextKey)
	if !exists {
		return nil, false
	}

	claims, ok := user.(*models.JWTClaims)
	return claims, ok
}

// Проверка, что пользователь аутентифицирован
func IsAuthenticated(c *gin.Context) bool {
	_, exists := GetCurrentUser(c)
	return exists
}
