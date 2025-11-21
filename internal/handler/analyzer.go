package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"trust-score-backend/internal/models"
	"trust-score-backend/internal/service"
	"trust-score-backend/internal/middleware"
)

type AnalyzerHandler struct {
	analyzerService *service.AnalyzerService
}

func NewAnalyzerHandler(analyzerService *service.AnalyzerService) *AnalyzerHandler {
	return &AnalyzerHandler{analyzerService: analyzerService}
}

func (h *AnalyzerHandler) Analyze(c *gin.Context) {
	var req models.AnalyzeRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Invalid request: " + err.Error(),
		})
		return
	}

	// Determine requested provider/model with defaults
	provider := strings.TrimSpace(req.Provider)
	if provider == "" {
		provider = "openrouter"
	}
	model := strings.TrimSpace(req.Model)
	if model == "" {
		model = "mistralai/mistral-7b-instruct:free"
	}

	// Premium gating: non-free models require subscription
	// Free if model contains ":free" OR provider is explicitly "groq" (groq is free tier)
	isFreeModel := strings.Contains(model, ":free") || strings.EqualFold(provider, "groq")

	// Read user claims (RequireAuth middleware already enforces auth)
	claims, _ := middleware.GetCurrentUser(c)
	if !isFreeModel && (claims == nil || !claims.IsPremium) {
		c.JSON(http.StatusPaymentRequired, models.ErrorResponse{
			Error: "Эта модель доступна только по подписке",
			RequiresSubscription: true,
		})
		return
	}

	result, err := h.analyzerService.AnalyzeWebsiteWith(req.URL, provider, model)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Analysis failed: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *AnalyzerHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "trust-score-backend",
	})
}
