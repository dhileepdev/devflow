package protocol

const Version = "devdoctor/v1alpha1"

type Status string

const (
	StatusDiagnosed    Status = "DIAGNOSED"
	StatusNoFindings   Status = "NO_FINDINGS"
	StatusInconclusive Status = "INCONCLUSIVE"
)

type Confidence string

const (
	ConfidenceHigh   Confidence = "HIGH"
	ConfidenceMedium Confidence = "MEDIUM"
	ConfidenceLow    Confidence = "LOW"
)

type Target struct {
	Context   string `json:"context"`
	Namespace string `json:"namespace"`
	Kind      string `json:"kind"`
	Name      string `json:"name"`
}

type Request struct {
	Version string `json:"version"`
	Target  Target `json:"target"`
}

type Evidence struct {
	ID      string `json:"id"`
	Source  string `json:"source"`
	Subject string `json:"subject"`
	Signal  string `json:"signal"`
	Value   string `json:"value"`
}

type Finding struct {
	RuleID      string     `json:"ruleId"`
	Title       string     `json:"title"`
	Confidence  Confidence `json:"confidence"`
	EvidenceIDs []string   `json:"evidenceIds"`
	NextSteps   []string   `json:"nextSteps"`
}

type Response struct {
	Version  string     `json:"version"`
	Target   Target     `json:"target"`
	Status   Status     `json:"status"`
	Complete bool       `json:"complete"`
	Evidence []Evidence `json:"evidence"`
	Findings []Finding  `json:"findings"`
}

func (r Response) ExitCode() int {
	if !r.Complete {
		return 2
	}

	switch r.Status {
	case StatusDiagnosed, StatusNoFindings:
		return 0
	default:
		return 2
	}
}
