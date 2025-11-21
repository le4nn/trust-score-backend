package models

type AnalyzeRequest struct {
    URL      string `json:"url" binding:"required,url"`
    Provider string `json:"provider"`
    Model    string `json:"model"`
}
