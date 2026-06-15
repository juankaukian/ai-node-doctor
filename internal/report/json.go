package report

import (
	"encoding/json"

	"github.com/ai-node-doctor/ai-node-doctor/internal/advisor"
	"github.com/ai-node-doctor/ai-node-doctor/internal/capacity"
	"github.com/ai-node-doctor/ai-node-doctor/internal/classifier"
	"github.com/ai-node-doctor/ai-node-doctor/internal/collect"
	"github.com/ai-node-doctor/ai-node-doctor/internal/optimizer"
	"github.com/ai-node-doctor/ai-node-doctor/internal/score"
	"github.com/ai-node-doctor/ai-node-doctor/internal/upgrade"
	"github.com/ai-node-doctor/ai-node-doctor/internal/usecase"
	"github.com/ai-node-doctor/ai-node-doctor/internal/validate"
)

type FullReport struct {
	Role           string                          `json:"role"`
	Inventory      collect.SystemInventory         `json:"inventory"`
	Optimization   optimizer.OptimizationResult    `json:"optimization"`
	Validation     validate.ValidationResult       `json:"validation"`
	Capacity       capacity.CapacityResult         `json:"capacity"`
	Classification classifier.ClassificationResult `json:"classification"`
	Score          score.ScoreResult               `json:"score"`
	UseCase        usecase.Result                  `json:"usecase"`
	Upgrade        upgrade.Recommendation          `json:"upgrade"`
	Advisor        *advisor.AdvisorResponse        `json:"advisor,omitempty"`
}

func JSON(r FullReport) ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}
