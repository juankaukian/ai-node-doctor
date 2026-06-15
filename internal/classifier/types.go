package classifier

type ClassificationResult struct {
	Roles []RoleSuitability `json:"roles"`
}

type RoleSuitability struct {
	Role        string   `json:"role"`
	Score       int      `json:"score"`
	Rating      string   `json:"rating"`
	Reasons     []string `json:"reasons,omitempty"`
	Blockers    []string `json:"blockers,omitempty"`
	Recommended bool     `json:"recommended"`
}
