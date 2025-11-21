package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"trust-score-backend/internal/middleware"
	"trust-score-backend/internal/models"
	"trust-score-backend/internal/service"
)

type BillingHandler struct {
	billing *service.BillingService
}

func NewBillingHandler(b *service.BillingService) *BillingHandler {
	return &BillingHandler{billing: b}
}

// GET /api/v1/billing/plans
func (h *BillingHandler) ListPlans(c *gin.Context) {
	plans := h.billing.ListPlans()
	c.JSON(http.StatusOK, gin.H{"plans": plans})
}

// GET /api/v1/billing/info
func (h *BillingHandler) GetInfo(c *gin.Context) {
	claims, ok := middleware.GetCurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Неавторизовано"})
		return
	}
	info, err := h.billing.GetBillingInfo(context.Background(), claims.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Ошибка получения биллинга: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, info)
}

// POST /api/v1/billing/card
func (h *BillingHandler) AddCard(c *gin.Context) {
	claims, ok := middleware.GetCurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Неавторизовано"})
		return
	}
	var req models.AddCardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Неверные данные: " + err.Error()})
		return
	}
	if err := h.billing.AddCard(context.Background(), claims.Email, req.CardNumber); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Ошибка добавления карты: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Карта добавлена"})
}

// POST /api/v1/billing/subscribe
func (h *BillingHandler) Subscribe(c *gin.Context) {
	claims, ok := middleware.GetCurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Неавторизовано"})
		return
	}
	var req models.SubscribeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Неверные данные: " + err.Error()})
		return
	}
	accessToken, err := h.billing.Subscribe(context.Background(), claims.Email, req.PlanID)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Не удалось оформить подписку: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"access_token": accessToken})
}

// POST /api/v1/billing/unsubscribe
func (h *BillingHandler) Unsubscribe(c *gin.Context) {
	claims, ok := middleware.GetCurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Неавторизовано"})
		return
	}
	accessToken, err := h.billing.Unsubscribe(context.Background(), claims.Email)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Не удалось отменить подписку: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"access_token": accessToken})
}
