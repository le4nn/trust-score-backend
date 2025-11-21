package service

import (
	"fmt"
	"strings"

	"trust-score-backend/internal/models"
)

type AnalyzerService struct {
	scraper    *ScraperService
	openRouter *OpenRouterService
	groq       *GroqService
	ml         *MLService
}

func NewAnalyzerService(scraper *ScraperService, openRouter *OpenRouterService, groq *GroqService, ml *MLService) *AnalyzerService {
	return &AnalyzerService{
		scraper:    scraper,
		openRouter: openRouter,
		groq:       groq,
		ml:         ml,
	}
}

func (s *AnalyzerService) AnalyzeWebsite(url string) (*models.AnalyzeResponse, error) {
	return s.AnalyzeWebsiteWith(url, "openrouter", "mistralai/mistral-7b-instruct:free")
}

// AnalyzeWebsiteWith allows selecting provider and model
func (s *AnalyzerService) AnalyzeWebsiteWith(url string, provider string, model string) (*models.AnalyzeResponse, error) {
	pageText, err := s.scraper.FetchPageText(url)
	if err != nil {
		return &models.AnalyzeResponse{
			TrustScore: 0,
			MLScore:    0,
			FinalScore: 0,
			Reason:     fmt.Sprintf("Не удалось получить доступ к сайту: %v. Сайт может быть недоступен, заблокирован или не существует.", err),
			Available:  false,
		}, nil
	}

	// Determine effective provider/model with fallback based on available API keys
	effProvider := strings.TrimSpace(provider)
	effModel := strings.TrimSpace(model)
	if effProvider == "" {
		effProvider = "openrouter"
	}
	if effModel == "" {
		effModel = "mistralai/mistral-7b-instruct:free"
	}

	if strings.EqualFold(effProvider, "openrouter") && s.openRouter.apiKey == "" && s.groq.apiKey != "" {
		effProvider = "groq"
		if effModel == "mistralai/mistral-7b-instruct:free" || effModel == "" || strings.Contains(effModel, ":free") {
			effModel = "llama-3.1-8b-instant"
		}
	} else if strings.EqualFold(effProvider, "groq") && s.groq.apiKey == "" && s.openRouter.apiKey != "" {
		effProvider = "openrouter"
		if effModel == "" {
			effModel = "mistralai/mistral-7b-instruct:free"
		}
	}

	// Route to selected (or fallback) provider
	var aiResult *models.AIAnalysisResult
	switch effProvider {
	case "groq":
		aiResult, err = s.groq.AnalyzeTextWithModel(pageText, effModel)
	default:
		aiResult, err = s.openRouter.AnalyzeTextWithModel(pageText, effModel)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to analyze with AI: %w", err)
	}

	mlScore, err := s.ml.PredictScore(pageText)
	if err != nil {
		return nil, fmt.Errorf("failed to get ML prediction: %w", err)
	}

	finalScore := (aiResult.TrustScore + mlScore) / 2

	return &models.AnalyzeResponse{
		TrustScore: aiResult.TrustScore,
		MLScore:    mlScore,
		FinalScore: finalScore,
		Reason:     aiResult.Reason,
		Available:  true,
	}, nil
}
