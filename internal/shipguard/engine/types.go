package engine

type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityInfo    Severity = "info"
)

func (s Severity) Valid() bool {
	switch s {
	case SeverityError, SeverityWarning, SeverityInfo:
		return true
	default:
		return false
	}
}

type Category string

const (
	CategoryResources   Category = "resources"
	CategorySecurity    Category = "security"
	CategoryReliability Category = "reliability"
	CategoryPolicy      Category = "policy"
	CategoryDependency  Category = "dependency"
)

type Evidence struct {
	Field            string `json:"field"`
	Actual           int64  `json:"actual"`
	Expected         int64  `json:"expected"`
	Unit             string `json:"unit"`
	Operator         string `json:"operator"`
	ActualQuantity   string `json:"actualQuantity,omitempty"`
	ExpectedQuantity string `json:"expectedQuantity,omitempty"`
	ActualState      string `json:"actualState,omitempty"`
	ExpectedState    string `json:"expectedState,omitempty"`
}

type Finding struct {
	RuleID      string    `json:"ruleId"`
	Resource    string    `json:"resource"`
	Severity    Severity  `json:"severity"`
	Message     string    `json:"message"`
	Evidence    *Evidence `json:"evidence,omitempty"`
	Remediation string    `json:"remediation,omitempty"`
}

type Report struct {
	SchemaVersion int       `json:"schemaVersion"`
	Findings      []Finding `json:"findings"`
}

func (r Report) HasErrors() bool {
	for _, finding := range r.Findings {
		if finding.Severity == SeverityError {
			return true
		}
	}

	return false
}

func (r Report) Count(severity Severity) int {
	count := 0

	for _, finding := range r.Findings {
		if finding.Severity == severity {
			count++
		}
	}

	return count
}
