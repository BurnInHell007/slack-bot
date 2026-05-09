package analyzer

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"slack-app/config"
	"slack-app/models"
)

type Client struct {
	endpoint string
	http     *http.Client
}

func New(cfg *config.Config) *Client {
	return &Client{
		endpoint: cfg.AnalyzeEndpoint,
		http: &http.Client{
			Timeout: 5 * time.Minute,
		},
	}
}

func (c *Client) Analyze(req *models.AnalyzeRequest) (*models.AnalyzeResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	const maxRetries = 10
	backoff := 2 * time.Second

	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			log.Printf("Retrying in %v (attempt %d/%d)...", backoff, attempt+1, maxRetries)
			time.Sleep(backoff)
			backoff *= 2
			if backoff > 60*time.Second {
				backoff = 60 * time.Second
			}
		}

		resp, err := c.http.Post(c.endpoint, "application/json", bytes.NewReader(body))
		if err != nil {
			log.Printf("HTTP request failed: %v", err)
			continue
		}

		respBody, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			log.Printf("Non-200 response (%d): %s", resp.StatusCode, string(respBody))
			continue
		}

		var result models.AnalyzeResponse
		if err := json.Unmarshal(respBody, &result); err != nil {
			log.Printf("JSON decode failed: %v, body: %s", err, string(respBody))
			continue
		}

		if result.Summary == "" || result.Description == "" {
			log.Printf("Incomplete response (summary=%q, description=%q), waiting for full result...", result.Summary, result.Description)
			continue
		}

		return &result, nil
	}

	return nil, fmt.Errorf("analyze endpoint did not return a complete response after %d attempts", maxRetries)
}
