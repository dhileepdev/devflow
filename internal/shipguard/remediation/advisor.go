package remediation

import (
	"context"
	"fmt"
	"sort"
	"time"
)

const maxFindings = 1000

type Advisor struct {
	Provider Provider
	Enabled  bool
	Timeout  time.Duration
}

func (a Advisor) Advise(
	ctx context.Context,
	findings []Finding,
) (Result, error) {
	result := Result{
		SchemaVersion:  1,
		ProviderStatus: "disabled",
		Advice:         make([]Advice, 0),
	}

	if len(findings) > maxFindings {
		return Result{}, fmt.Errorf(
			"too many findings",
		)
	}

	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	unique := make(map[string]bool)

	for _, finding := range findings {
		if finding.RuleID == "" {
			return Result{}, fmt.Errorf(
				"finding has no rule identifier",
			)
		}

		switch finding.Severity {
		case "error", "warning", "note":
		default:
			return Result{}, fmt.Errorf(
				"unsupported finding severity",
			)
		}

		unique[finding.RuleID] = true
	}

	ruleIDs := make([]string, 0, len(unique))

	for ruleID := range unique {
		ruleIDs = append(ruleIDs, ruleID)
	}

	sort.Strings(ruleIDs)

	approved := make([]string, 0, len(ruleIDs))

	for _, ruleID := range ruleIDs {
		guidance, exists := Lookup(ruleID)

		if !exists {
			guidance = Guidance{
				RuleID:      ruleID,
				Explanation: "No curated remediation is available for this rule.",
				Actions: []string{
					"Review the original deterministic finding.",
					"Consult the approved rule documentation.",
				},
				Verification: "Repeat deterministic validation.",
			}
		} else {
			approved = append(approved, ruleID)
		}

		result.Advice = append(
			result.Advice,
			Advice{
				Source:   SourceCatalog,
				Guidance: guidance,
			},
		)
	}

	if len(approved) == 0 {
		result.ProviderStatus = "not-needed"
		return result, nil
	}

	if !a.Enabled {
		return result, nil
	}

	if a.Provider == nil {
		result.ProviderStatus = "unavailable"
		return result, nil
	}

	timeout := a.Timeout

	if timeout == 0 {
		timeout = 5 * time.Second
	}

	if timeout < 0 || timeout > 30*time.Second {
		return Result{}, fmt.Errorf(
			"invalid provider timeout",
		)
	}

	request := ProviderRequest{
		SchemaVersion: 1,
		RuleIDs:       approved,
	}

	providerCtx, cancel := context.WithTimeout(
		ctx,
		timeout,
	)

	defer cancel()

	response, err := a.Provider.Suggest(
		providerCtx,
		request,
	)

	if providerCtx.Err() != nil {
		result.ProviderStatus = "cancelled-or-timeout"
		return result, nil
	}

	if err != nil {
		// Do not expose raw provider errors.
		result.ProviderStatus = "unavailable"
		return result, nil
	}

	if err := ValidateResponse(
		request,
		response,
	); err != nil {
		result.ProviderStatus = "invalid-response"
		return result, nil
	}

	sort.Slice(
		response.Suggestions,
		func(i, j int) bool {
			return response.Suggestions[i].RuleID <
				response.Suggestions[j].RuleID
		},
	)

	for _, guidance := range response.Suggestions {
		result.Advice = append(
			result.Advice,
			Advice{
				Source:   SourceAI,
				Guidance: guidance,
			},
		)
	}

	result.ProviderStatus = "completed"

	return result, nil
}
