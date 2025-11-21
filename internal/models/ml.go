package models

type MLRequest struct {
	Text string `json:"text"`
}

type MLResponse struct {
	MLScore float64 `json:"ml_score"`
}
