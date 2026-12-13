package reporting

type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityNote    Severity = "note"
)

type ExecutionStatus string

const (
	StatusComplete ExecutionStatus = "complete"
	StatusFailed   ExecutionStatus = "failed"
	StatusPartial  ExecutionStatus = "partial"
)

type Rule struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Severity    Severity `json:"severity"`
	HelpURI     string   `json:"helpUri,omitempty"`
}

type Location struct {
	Path   string `json:"path"`
	Line   int    `json:"line,omitempty"`
	Column int    `json:"column,omitempty"`
}

type Finding struct {
	RuleID      string   `json:"ruleId"`
	Severity    Severity `json:"severity"`
	Message     string   `json:"message"`
	Subject     string   `json:"subject"`
	Location    Location `json:"location"`
	Fingerprint string   `json:"fingerprint,omitempty"`
}

type Report struct {
	SchemaVersion int             `json:"schemaVersion"`
	ToolVersion   string          `json:"toolVersion"`
	Status        ExecutionStatus `json:"status"`
	Rules         []Rule          `json:"rules"`
	Findings      []Finding       `json:"findings"`
}

type Summary struct {
	Errors   int `json:"errors"`
	Warnings int `json:"warnings"`
	Notes    int `json:"notes"`
}

func (r Report) Summary() Summary {
	var result Summary

	for _, finding := range r.Findings {
		switch finding.Severity {
		case SeverityError:
			result.Errors++

		case SeverityWarning:
			result.Warnings++

		case SeverityNote:
			result.Notes++
		}
	}

	return result
}

func (r Report) ExitCode() int {
	if r.Status != StatusComplete {
		return 2
	}

	for _, finding := range r.Findings {
		switch finding.Severity {
		case SeverityError:
			return 1

		case SeverityWarning, SeverityNote:
			// Non-blocking findings.

		default:
			return 2
		}
	}

	return 0
}
