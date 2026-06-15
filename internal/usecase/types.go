package usecase

type Result struct {
	UseCases []Suitability `json:"use_cases"`
}

type Suitability struct {
	UseCase          string   `json:"use_case"`
	Score            int      `json:"score"`
	Rating           string   `json:"rating"`
	Recommended      bool     `json:"recommended"`
	Reasoning        string   `json:"reasoning"`
	Blockers         []string `json:"blockers,omitempty"`
	SuggestedRuntime string   `json:"suggested_runtime"`
}
