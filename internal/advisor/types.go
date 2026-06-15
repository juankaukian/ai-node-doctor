package advisor

import (
	"github.com/ai-node-doctor/ai-node-doctor/internal/capacity"
	"github.com/ai-node-doctor/ai-node-doctor/internal/classifier"
	"github.com/ai-node-doctor/ai-node-doctor/internal/collect"
	"github.com/ai-node-doctor/ai-node-doctor/internal/optimizer"
	"github.com/ai-node-doctor/ai-node-doctor/internal/score"
	"github.com/ai-node-doctor/ai-node-doctor/internal/upgrade"
	"github.com/ai-node-doctor/ai-node-doctor/internal/usecase"
	"github.com/ai-node-doctor/ai-node-doctor/internal/validate"
)

type AdvisorRequest struct {
	Role           string                          `json:"role"`
	Scan           collect.SystemInventory         `json:"scan"`
	Optimization   optimizer.OptimizationResult    `json:"optimization"`
	Validation     validate.ValidationResult       `json:"validation"`
	Capacity       capacity.CapacityResult         `json:"capacity"`
	Classification classifier.ClassificationResult `json:"classification"`
	Score          score.ScoreResult               `json:"score"`
	UseCase        usecase.Result                  `json:"usecase"`
	Upgrade        upgrade.Recommendation          `json:"upgrade"`
}

type AdvisorResponse struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Content  string `json:"content"`
	Error    string `json:"error,omitempty"`
}

type Client interface {
	Advise(req AdvisorRequest) (AdvisorResponse, error)
}

type Options struct {
	Provider      string
	Model         string
	OpenAIBaseURL string
	OllamaBaseURL string
}
