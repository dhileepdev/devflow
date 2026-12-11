package policy

type Status string

const (
	Pass    Status = "PASS"
	Fail    Status = "FAIL"
	Unknown Status = "UNKNOWN"
)

type Environment string

const (
	Development Environment = "development"
	Production  Environment = "production"
)

type Container struct {
	Name string `json:"name"`

	Image    string `json:"image"`
	Registry string `json:"registry"`

	DigestPinned bool `json:"digestPinned"`
	Privileged   bool `json:"privileged"`
	RunAsNonRoot bool `json:"runAsNonRoot"`

	Requests map[string]string `json:"requests"`
	Limits   map[string]string `json:"limits"`
}

type Workload struct {
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Namespace string `json:"namespace"`

	Labels     map[string]string `json:"labels"`
	Containers []Container       `json:"containers"`
}

type Input struct {
	Environment Environment `json:"environment"`

	Workload Workload `json:"workload"`
}

type Violation struct {
	ID        string `json:"id"`
	Severity  string `json:"severity"`
	Message   string `json:"message"`
	Container string `json:"container"`
}

type Decision struct {
	Status       Status      `json:"status"`
	PolicySHA256 string      `json:"policySha256"`
	Violations   []Violation `json:"violations"`
	Error        string      `json:"error,omitempty"`
}
