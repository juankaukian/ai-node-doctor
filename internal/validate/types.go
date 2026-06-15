package validate

type ValidationResult struct {
	Role   string            `json:"role"`
	Checks []ValidationCheck `json:"checks"`
}

type ValidationCheck struct {
	ID       string `json:"id"`
	Status   string `json:"status"`
	Message  string `json:"message"`
	Severity string `json:"severity,omitempty"`
}

const (
	StatusPass = "PASS"
	StatusWarn = "WARN"
	StatusFail = "FAIL"
)
