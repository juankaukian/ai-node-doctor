package upgrade

type Recommendation struct {
	Goal                      string             `json:"goal"`
	CurrentBottlenecks        []string           `json:"current_bottlenecks,omitempty"`
	NoUpgradeNeededFor        []string           `json:"no_upgrade_needed_for,omitempty"`
	RecommendedUpgrades       []UpgradeOption    `json:"recommended_upgrades,omitempty"`
	AvoidSpendingOn           []string           `json:"avoid_spending_on,omitempty"`
	CloudAlternatives         []CloudAlternative `json:"cloud_alternatives,omitempty"`
	NextBestAction            string             `json:"next_best_action,omitempty"`
	BestNextUpgrade           string             `json:"best_next_upgrade,omitempty"`
	RecommendedTargetProfiles []string           `json:"recommended_target_profiles,omitempty"`
	ExpectedImprovementNotes  []string           `json:"expected_improvement_notes,omitempty"`
}

type UpgradeOption struct {
	Title               string   `json:"title"`
	TargetProfile       string   `json:"target_profile"`
	Why                 string   `json:"why"`
	ExpectedImprovement string   `json:"expected_improvement"`
	Caveats             []string `json:"caveats,omitempty"`
	Priority            string   `json:"priority"`
}

type CloudAlternative struct {
	Title string `json:"title"`
	Why   string `json:"why"`
}
