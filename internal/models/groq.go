package models

type GroqRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type GroqResponse struct {
	ID      string   `json:"id"`
	Choices []Choice `json:"choices"`
}
