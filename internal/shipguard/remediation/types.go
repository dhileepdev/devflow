package remediation

import "context"

type Finding struct {
	RuleID   string `json:"ruleId"`
	Severity string `json:"severity"`
	Subject  string `json:"subject"`
}

type Guidance struct {
	RuleID       string   `json:"ruleId"`
	Explanation  string   `json:"explanation"`
	Actions      []string `json:"actions"`
	Verification string   `json:"verification"`
}

type ProviderRequest struct {
	SchemaVersion int      `json:"schemaVersion"`
	RuleIDs       []string `json:"ruleIds"`
}

type ProviderResponse struct {
	SchemaVersion int        `json:"schemaVersion"`
	Suggestions   []Guidance `json:"suggestions"`
}

type Provider interface {
	Suggest(
		ctx context.Context,
		request ProviderRequest,
	) (ProviderResponse, error)
}

type Source string

const (
	SourceCatalog Source = "catalog"
	SourceAI      Source = "ai"
)

type Advice struct {
	Source   Source   `json:"source"`
	Guidance Guidance `json:"guidance"`
}

type Result struct {
	SchemaVersion  int      `json:"schemaVersion"`
	ProviderStatus string   `json:"providerStatus"`
	Advice         []Advice `json:"advice"`
}
