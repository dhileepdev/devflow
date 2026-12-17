package adapters

import (
	"context"
	"fmt"
	"strings"

	"example.com/devflow/internal/shipguard/pipeline"
	"example.com/devflow/internal/shipguard/policy"
)

type PolicyStage struct {
	Evaluator *policy.Evaluator
	Input     policy.Input
}

func (s PolicyStage) Name() string {
	return "policy"
}

func (s PolicyStage) Run(
	ctx context.Context,
) (pipeline.StageResult, error) {
	if s.Evaluator == nil {
		return pipeline.StageResult{},
			fmt.Errorf("missing policy evaluator")
	}

	decision := s.Evaluator.Evaluate(
		ctx,
		s.Input,
	)

	result := pipeline.StageResult{
		Name:     s.Name(),
		Status:   pipeline.Status(decision.Status),
		Findings: make([]pipeline.Finding, 0),
	}

	if result.Status == pipeline.StatusUnknown {
		result.Reason = "policy evaluation incomplete"
	}

	for _, violation := range decision.Violations {
		container := violation.Container

		if container == "" {
			container = "_workload"
		}

		subject := strings.Join(
			[]string{
				s.Input.Workload.Kind,
				s.Input.Workload.Namespace,
				s.Input.Workload.Name,
				container,
			},
			"/",
		)

		result.Findings = append(
			result.Findings,
			pipeline.Finding{
				RuleID:   violation.ID,
				Severity: violation.Severity,
				Message:  violation.Message,
				Subject:  subject,
			},
		)
	}

	return result, nil
}
