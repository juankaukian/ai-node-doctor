package capacity

type CapacityResult struct {
	AcceleratorSource string                        `json:"accelerator_source"`
	AvailableBytes    uint64                        `json:"available_bytes"`
	Recommendations   []ModelCapacityRecommendation `json:"recommendations"`
}

type ModelCapacityRecommendation struct {
	ModelClass                    string   `json:"model_class"`
	Quantization                  string   `json:"quantization"`
	ParametersBillions            int      `json:"parameters_billions"`
	MemoryRequiredBytes           uint64   `json:"memory_required_bytes"`
	AvailableMemoryBytes          uint64   `json:"available_memory_bytes"`
	MemoryRequiredGiB             float64  `json:"memory_required_gib"`
	AvailableMemoryGiB            float64  `json:"available_memory_gib"`
	Classification                string   `json:"classification"`
	Reasoning                     string   `json:"reasoning"`
	ExpectedRuntimeFamily         string   `json:"expected_runtime_family"`
	FitsInMemory                  bool     `json:"fits_in_memory"`
	ExpectedPerformance           string   `json:"expected_performance"`
	EstimatedTokensPerSecondRange string   `json:"estimated_tokens_per_second_range"`
	RecommendedUse                string   `json:"recommended_use"`
	Caveats                       []string `json:"caveats,omitempty"`
}
