package models

type AnalyzeRequest struct {
	Prompt string `json:"prompt"`
}

type AnalyzeResponse struct {
	ResponseType string `json:"response_type"`
	Summary      string `json:"summary"`
	Description  string `json:"description"`
}
