package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"trust-score-backend/internal/models"
)

type MLService struct {
	modelURL string
	client   *http.Client
}

func NewMLService(modelURL string) *MLService {
	return &MLService{
		modelURL: modelURL,
		client:   &http.Client{},
	}
}

func (s *MLService) PredictScore(text string) (float64, error) {
	requestBody := models.MLRequest{Text: text}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", s.modelURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("failed to send request to ML model: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("ML model returned status %d: %s", resp.StatusCode, string(body))
	}

	var mlResp models.MLResponse
	if err := json.Unmarshal(body, &mlResp); err != nil {
		return 0, fmt.Errorf("failed to unmarshal ML response: %w", err)
	}

	return mlResp.MLScore, nil
}
