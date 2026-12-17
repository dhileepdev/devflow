package pipeline

import "context"

type Status string

const (
	StatusPass    Status = "PASS"
	StatusFail    Status = "FAIL"
	StatusUnknown Status = "UNKNOWN"
	StatusSkipped Status = "SKIPPED"
)

type Finding struct {
	RuleID   string `json:"ruleId"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
	Subject  string `json:"subject"`
}

type Evidence struct {
	ArtifactSHA256 string `json:"artifactSha256"`
	PolicySHA256   string `json:"policySha256,omitempty"`
}

type StageResult struct {
	Name     string    `json:"name"`
	Status   Status    `json:"status"`
	Required bool      `json:"required"`
	Findings []Finding `json:"findings"`
	Reason   string    `json:"reason,omitempty"`
}

type Stage interface {
	Name() string

	Run(
		ctx context.Context,
	) (StageResult, error)
}

type Requirement struct {
	Name     string
	Required bool
}

type Result struct {
	SchemaVersion int           `json:"schemaVersion"`
	Status        Status        `json:"status"`
	Complete      bool          `json:"complete"`
	Evidence      Evidence      `json:"evidence"`
	Stages        []StageResult `json:"stages"`
}

func (r Result) ExitCode() int {
	switch r.Status {
	case StatusFail:
		return 1

	case StatusPass:
		if r.Complete {
			return 0
		}

		return 2

	default:
		return 2
	}
}
