package advisor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type OpenAIClient struct {
	BaseURL string
	Model   string
	APIKey  string
	HTTP    *http.Client
}

func NewOpenAI(opts Options) *OpenAIClient {
	base := opts.OpenAIBaseURL
	if base == "" {
		base = os.Getenv("OPENAI_BASE_URL")
	}
	if base == "" {
		base = "https://api.openai.com/v1"
	}
	model := opts.Model
	if model == "" {
		model = "gpt-4.1"
	}
	return &OpenAIClient{BaseURL: strings.TrimRight(base, "/"), Model: model, APIKey: os.Getenv("OPENAI_API_KEY"), HTTP: &http.Client{Timeout: 45 * time.Second}}
}

func (c *OpenAIClient) Advise(req AdvisorRequest) (AdvisorResponse, error) {
	if c.APIKey == "" && strings.Contains(c.BaseURL, "api.openai.com") {
		return AdvisorResponse{Provider: "openai", Model: c.Model}, fmt.Errorf("OPENAI_API_KEY is not set")
	}
	prompt, err := BuildPrompt(req)
	if err != nil {
		return AdvisorResponse{}, err
	}
	body := map[string]any{
		"model": c.Model,
		"messages": []map[string]string{
			{"role": "system", "content": SystemPrompt},
			{"role": "user", "content": prompt},
		},
		"temperature": 0.2,
	}
	b, _ := json.Marshal(body)
	httpReq, err := http.NewRequest(http.MethodPost, c.BaseURL+"/chat/completions", bytes.NewReader(b))
	if err != nil {
		return AdvisorResponse{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	resp, err := c.HTTP.Do(httpReq)
	if err != nil {
		return AdvisorResponse{Provider: "openai", Model: c.Model}, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return AdvisorResponse{Provider: "openai", Model: c.Model}, fmt.Errorf("advisor returned %s: %s", resp.Status, string(data))
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return AdvisorResponse{Provider: "openai", Model: c.Model}, err
	}
	if len(parsed.Choices) == 0 {
		return AdvisorResponse{Provider: "openai", Model: c.Model}, fmt.Errorf("advisor returned no choices")
	}
	return AdvisorResponse{Provider: "openai", Model: c.Model, Content: parsed.Choices[0].Message.Content}, nil
}
