package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"trust-score-backend/internal/middleware"
	"trust-score-backend/internal/models"
	"trust-score-backend/internal/service"
)

type AuthHandler struct {
	authService *service.MongoAuthService
}

func NewAuthHandler(authService *service.MongoAuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// POST /api/v1/auth/register
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Invalid request: " + err.Error(),
		})
		return
	}

	result, err := h.authService.Register(&req)
	if err != nil {
		if errors.Is(err, service.ErrUserAlreadyExists) {
			c.JSON(http.StatusConflict, models.ErrorResponse{
				Error: "Пользователь с таким email уже существует",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Ошибка регистрации: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, result)
}

// POST /api/v1/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Invalid request: " + err.Error(),
		})
		return
	}

	result, err := h.authService.Login(&req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Error: "Неверный email или пароль",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Ошибка авторизации: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// POST /api/v1/auth/refresh
func (h *AuthHandler) RefreshTokens(c *gin.Context) {
	var req models.RefreshTokenRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Invalid request: " + err.Error(),
		})
		return
	}

	result, err := h.authService.RefreshTokens(&req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidRefreshToken) {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Error: "Недействительный refresh token",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Ошибка обновления токенов: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// POST /api/v1/auth/logout
func (h *AuthHandler) Logout(c *gin.Context) {
	var req models.RefreshTokenRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Invalid request: " + err.Error(),
		})
		return
	}

	if err := h.authService.Logout(req.RefreshToken); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Ошибка выхода: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Успешный выход из системы",
	})
}

// GET /api/v1/auth/me
func (h *AuthHandler) GetProfile(c *gin.Context) {
	user, exists := middleware.GetCurrentUser(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{
			Error: "Пользователь не аутентифицирован",
		})
		return
	}

	// Получаем полную информацию о пользователе из БД
	fullUser, err := h.authService.GetUserByID(user.UserID)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error: "Пользователь не найден",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Ошибка получения профиля: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, fullUser)
}

// POST /api/v1/auth/forgot-password
func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req models.ForgotPasswordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Неверный формат запроса: " + err.Error(),
		})
		return
	}

	resetToken, err := h.authService.ForgotPassword(req.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Ошибка создания токена сброса: " + err.Error(),
		})
		return
	}

	// В реальном приложении токен отправляется на email
	// Здесь возвращаем его для тестирования
	c.JSON(http.StatusOK, gin.H{
		"message": "Если email существует, на него будет отправлена ссылка для сброса пароля",
		"reset_token": resetToken, // TODO: Удалить в продакшене
	})
}

// POST /api/v1/auth/reset-password
func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req models.ResetPasswordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Неверный формат запроса: " + err.Error(),
		})
		return
	}

	err := h.authService.ResetPassword(req.Token, req.NewPassword)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Ошибка сброса пароля: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Пароль успешно изменен",
	})
}
