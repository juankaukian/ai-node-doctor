package advisor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type OllamaClient struct {
	BaseURL string
	Model   string
	HTTP    *http.Client
}

func NewOllama(opts Options) *OllamaClient {
	base := opts.OllamaBaseURL
	if base == "" {
		base = "http://localhost:11434"
	}
	model := opts.Model
	if model == "" {
		model = "llama3.1"
	}
	return &OllamaClient{BaseURL: strings.TrimRight(base, "/"), Model: model, HTTP: &http.Client{Timeout: 60 * time.Second}}
}

func (c *OllamaClient) Advise(req AdvisorRequest) (AdvisorResponse, error) {
	prompt, err := BuildPrompt(req)
	if err != nil {
		return AdvisorResponse{}, err
	}
	body := map[string]any{
		"model":  c.Model,
		"stream": false,
		"messages": []map[string]string{
			{"role": "system", "content": SystemPrompt},
			{"role": "user", "content": prompt},
		},
	}
	b, _ := json.Marshal(body)
	resp, err := c.HTTP.Post(c.BaseURL+"/api/chat", "application/json", bytes.NewReader(b))
	if err != nil {
		return AdvisorResponse{Provider: "ollama", Model: c.Model}, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return AdvisorResponse{Provider: "ollama", Model: c.Model}, fmt.Errorf("ollama returned %s: %s", resp.Status, string(data))
	}
	var parsed struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return AdvisorResponse{Provider: "ollama", Model: c.Model}, err
	}
	return AdvisorResponse{Provider: "ollama", Model: c.Model, Content: parsed.Message.Content}, nil
}
