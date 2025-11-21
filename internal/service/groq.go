package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"trust-score-backend/internal/models"
)

type GroqService struct {
	apiKey string
	apiURL string
	client *http.Client
}

func NewGroqService(apiKey, apiURL string) *GroqService {
	return &GroqService{
		apiKey: apiKey,
		apiURL: apiURL,
		client: &http.Client{},
	}
}

func (s *GroqService) AnalyzeText(text string) (*models.AIAnalysisResult, error) {
	return s.AnalyzeTextWithModel(text, "llama-3.1-8b-instant")
}

func (s *GroqService) AnalyzeTextWithModel(text string, model string) (*models.AIAnalysisResult, error) {
	prompt := fmt.Sprintf(`Проанализируй текст этого сайта и верни JSON с оценкой доверия trust_score (0-100) и причиной reason.
Оценка trust_score должна отражать надежность интернет-магазина на основе:
- Наличия контактной информации
- Профессионального языка и признаков дизайна
- Подозрительных заявлений или нереалистичных скидок
- Индикаторов безопасности (HTTPS, упоминания политики конфиденциальности)
- Общей достоверности

Текст сайта:
%s

Верни ТОЛЬКО валидный JSON в точном формате (reason должен быть на русском языке): {"trust_score": <число>, "reason": "<объяснение на русском>"}`, text)
	if strings.TrimSpace(model) == "" {
		model = "llama-3.1-8b-instant"
	}

	reqBody := models.GroqRequest{
		Model: model,
		Messages: []models.Message{
			{Role: "user", Content: prompt},
		},
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", s.apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.apiKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var groqResp models.GroqResponse
	if err := json.Unmarshal(body, &groqResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}
	if len(groqResp.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	content := groqResp.Choices[0].Message.Content
	startIdx := strings.Index(content, "{")
	endIdx := strings.LastIndex(content, "}")
	if startIdx == -1 || endIdx == -1 {
		return nil, fmt.Errorf("no JSON found in AI response")
	}
	jsonContent := content[startIdx : endIdx+1]
	var result models.AIAnalysisResult
	if err := json.Unmarshal([]byte(jsonContent), &result); err != nil {
		return nil, fmt.Errorf("failed to parse AI analysis result: %w", err)
	}
	return &result, nil
}
