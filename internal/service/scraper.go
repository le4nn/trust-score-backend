package service

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type ScraperService struct {
	client *http.Client
}

func NewScraperService() *ScraperService {
	return &ScraperService{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (s *ScraperService) FetchPageText(url string) (string, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; TrustScoreBot/1.0)")
	
	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("website is unavailable or unreachable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("website returned error status %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to parse HTML: %w", err)
	}

	doc.Find("script, style").Remove()
	text := doc.Find("body").Text()
	text = strings.Join(strings.Fields(text), " ")

	if len(text) > 5000 {
		text = text[:5000]
	}

	return text, nil
}
