package models

type AnalyzeResponse struct {
	TrustScore  float64 `json:"trust_score"`
	MLScore     float64 `json:"ml_score"`
	FinalScore  float64 `json:"final_score"`
	Reason      string  `json:"reason"`
	Available   bool    `json:"available"`
}

type ErrorResponse struct {
	Error string `json:"error"`
	RequiresSubscription bool `json:"requires_subscription,omitempty"`
}
