package analysis

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/lazerion/scale-sniff/internal/config"
	"github.com/lazerion/scale-sniff/internal/metric"
)

type AiClient interface {
	Analyze(ctx context.Context, input *metric.QueryContext) (*ScalingAnalysisResult, error)
}

type ScalingAnalysisResult struct {
	Ineffective    *bool  `json:"ineffective"` // nil = not decisive
	Reason         string `json:"reason"`
	Recommendation string `json:"recommendation"`
}

type HFClient struct {
	Token string
	Model string
	URL   string
}

func NewHFClient(cfg *config.Config) AiClient {
	const HfModel = "google/gemma-2-2b-it"
	const hfUrl = "https://router.huggingface.co/v1/chat/completions"

	var token string
	var model string
	var url string
	if token = cfg.HuggingFace.Token; token == "" {
		token = os.Getenv("HUGGINGFACE_TOKEN")
	}
	if model = cfg.HuggingFace.Model; model == "" {
		model = HfModel
	}
	if url = cfg.HuggingFace.URL; url == "" {
		url = hfUrl
	}
	return &HFClient{
		Token: token,
		Model: model,
		URL:   url,
	}
}

func (c *HFClient) Analyze(ctx context.Context, input *metric.QueryContext) (*ScalingAnalysisResult, error) {
	if c.Token == "" {
		return nil, fmt.Errorf("HuggingFace environment/token variable not set")
	}

	prompt := buildAIPrompt(input)

	reqBody := map[string]interface{}{
		"model": c.Model,
		"messages": []map[string]string{
			{
				"role":    "user",
				"content": prompt,
			},
		},
		"max_tokens":  250,
		"temperature": 0.0,
	}

	body, _ := json.Marshal(reqBody)
	// Retry loops for model loading
	for attempt := 0; attempt < 3; attempt++ {
		httpReq, _ := http.NewRequestWithContext(ctx, "POST", c.URL, bytes.NewReader(body))
		httpReq.Header.Set("Authorization", "Bearer "+c.Token)
		httpReq.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(httpReq)
		if err != nil {
			return nil, fmt.Errorf("HF request error: %w", err)
		}

		respBytes, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		// HF chat-completions response shape
		var hfResp struct {
			Error   string `json:"error"`
			Message string `json:"message"`
			Choices []struct {
				Message struct {
					Role    string `json:"role"`
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}

		_ = json.Unmarshal(respBytes, &hfResp)

		// Handle model loading
		if resp.StatusCode == 503 && strings.Contains(string(respBytes), "currently loading") {
			if attempt < 2 {
				time.Sleep(15 * time.Second)
				continue
			}
			return nil, fmt.Errorf("model loading timeout: %s", hfResp.Error)
		}

		if resp.StatusCode != 200 {
			return nil, fmt.Errorf("HF API error %d: %s\nRaw: %s", resp.StatusCode, hfResp.Error, string(respBytes))
		}

		// Extract content from choices
		if len(hfResp.Choices) == 0 {
			return nil, fmt.Errorf("HF API returned no choices: %s", string(respBytes))
		}

		rawText := hfResp.Choices[0].Message.Content
		cleanJSON := extractJSON(rawText)

		var result ScalingAnalysisResult
		if err := json.Unmarshal([]byte(cleanJSON), &result); err != nil {
			return nil, fmt.Errorf("invalid JSON from model: %w\nRaw: %s", err, cleanJSON)
		}

		return &result, nil
	}

	return nil, fmt.Errorf("failed all retries")
}

// Extract JSON { ... } from within model text
func extractJSON(text string) string {
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start != -1 && end != -1 && end > start {
		return text[start : end+1]
	}
	return strings.TrimSpace(text)
}
