package score

type ScoreResult struct {
	OverallAIReadiness          Score          `json:"overall_ai_readiness"`
	LocalAIScore                Score          `json:"local_ai_score"`
	KubernetesGPUWorkerScore    Score          `json:"kubernetes_gpu_worker_score"`
	ProductionInferenceScore    Score          `json:"production_inference_score"`
	LLMDevelopmentScore         Score          `json:"llm_development_score"`
	KubernetesControlPlaneScore Score          `json:"kubernetes_control_plane_score"`
	Breakdown                   ScoreBreakdown `json:"breakdown"`
}

type Score struct {
	Value          int      `json:"value"`
	Level          string   `json:"level"`
	Explanation    string   `json:"explanation"`
	KeyStrengths   []string `json:"key_strengths,omitempty"`
	KeyLimitations []string `json:"key_limitations,omitempty"`
}

type ScoreBreakdown struct {
	Compute              ScoreItem `json:"compute"`
	Memory               ScoreItem `json:"memory"`
	AcceleratorEcosystem ScoreItem `json:"accelerator_ecosystem"`
	LocalInference       ScoreItem `json:"local_inference"`
	KubernetesReadiness  ScoreItem `json:"kubernetes_readiness"`
	ProductionInference  ScoreItem `json:"production_inference"`
	Storage              ScoreItem `json:"storage"`
}

type ScoreItem struct {
	Value       int    `json:"value"`
	Level       string `json:"level"`
	Explanation string `json:"explanation"`
}
