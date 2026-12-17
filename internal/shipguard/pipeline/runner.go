package pipeline

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var (
	stageNamePattern = regexp.MustCompile(
		`^[a-z][a-z0-9-]{0,63}$`,
	)

	digestPattern = regexp.MustCompile(
		`^[a-f0-9]{64}$`,
	)
)

type Runner struct {
	requirements []Requirement
	stages       map[string]Stage
}

func NewRunner(
	requirements []Requirement,
	stages []Stage,
) (*Runner, error) {
	if len(requirements) == 0 ||
		len(requirements) > 100 {

		return nil, fmt.Errorf(
			"invalid requirement count",
		)
	}

	requiredNames := make(map[string]bool)
	hasRequired := false

	for _, requirement := range requirements {
		if !stageNamePattern.MatchString(
			requirement.Name,
		) {
			return nil, fmt.Errorf(
				"invalid requirement name",
			)
		}

		if requiredNames[requirement.Name] {
			return nil, fmt.Errorf(
				"duplicate requirement",
			)
		}

		requiredNames[requirement.Name] = true

		if requirement.Required {
			hasRequired = true
		}
	}

	if !hasRequired {
		return nil, fmt.Errorf(
			"at least one required stage is necessary",
		)
	}

	registry := make(map[string]Stage)

	for _, stage := range stages {
		if stage == nil {
			return nil, fmt.Errorf("nil stage")
		}

		name := stage.Name()

		if !requiredNames[name] {
			return nil, fmt.Errorf(
				"unplanned stage: %s",
				name,
			)
		}

		if _, exists := registry[name]; exists {
			return nil, fmt.Errorf(
				"duplicate stage: %s",
				name,
			)
		}

		registry[name] = stage
	}

	plan := append(
		[]Requirement(nil),
		requirements...,
	)

	return &Runner{
		requirements: plan,
		stages:       registry,
	}, nil
}

func (r *Runner) Run(
	ctx context.Context,
	evidence Evidence,
) (Result, error) {
	if !digestPattern.MatchString(
		evidence.ArtifactSHA256,
	) {
		return Result{}, fmt.Errorf(
			"invalid artifact digest",
		)
	}

	if evidence.PolicySHA256 != "" &&
		!digestPattern.MatchString(
			evidence.PolicySHA256,
		) {
		return Result{}, fmt.Errorf(
			"invalid policy digest",
		)
	}

	result := Result{
		SchemaVersion: 1,
		Status:        StatusPass,
		Complete:      true,
		Evidence:      evidence,
		Stages:        make([]StageResult, 0),
	}

	for _, requirement := range r.requirements {
		stageResult := r.runStage(
			ctx,
			requirement,
		)

		result.Stages = append(
			result.Stages,
			stageResult,
		)

		if stageResult.Status == StatusFail {
			result.Status = StatusFail
		}

		if requirement.Required &&
			(stageResult.Status == StatusUnknown ||
				stageResult.Status == StatusSkipped) {

			result.Complete = false

			if result.Status != StatusFail {
				result.Status = StatusUnknown
			}
		}
	}

	return result, nil
}

func (r *Runner) runStage(
	ctx context.Context,
	requirement Requirement,
) StageResult {
	if ctx.Err() != nil {
		return unavailable(
			requirement,
			"execution cancelled",
		)
	}

	stage, exists := r.stages[requirement.Name]

	if !exists {
		return unavailable(
			requirement,
			"stage not registered",
		)
	}

	outcome, err := stage.Run(ctx)

	if ctx.Err() != nil {
		return unavailable(
			requirement,
			"execution cancelled",
		)
	}

	if err != nil {
		// Do not expose unrestricted stage errors.
		return unavailable(
			requirement,
			"stage execution failed",
		)
	}

	if err := validateStageResult(outcome); err != nil {
		return unavailable(
			requirement,
			"invalid stage evidence",
		)
	}

	// The execution plan owns stage identity
	// and required/optional classification.
	outcome.Name = requirement.Name
	outcome.Required = requirement.Required

	outcome.Findings = append(
		[]Finding{},
		outcome.Findings...,
	)

	sort.SliceStable(
		outcome.Findings,
		func(i, j int) bool {
			a := outcome.Findings[i]
			b := outcome.Findings[j]

			if a.RuleID != b.RuleID {
				return a.RuleID < b.RuleID
			}

			if a.Subject != b.Subject {
				return a.Subject < b.Subject
			}

			if a.Severity != b.Severity {
				return a.Severity < b.Severity
			}

			return a.Message < b.Message
		},
	)

	return outcome
}

func unavailable(
	requirement Requirement,
	reason string,
) StageResult {
	status := StatusUnknown

	if !requirement.Required {
		status = StatusSkipped
	}

	return StageResult{
		Name:     requirement.Name,
		Required: requirement.Required,
		Status:   status,
		Findings: make([]Finding, 0),
		Reason:   reason,
	}
}

func validateStageResult(
	result StageResult,
) error {
	if len(result.Findings) > 10000 {
		return fmt.Errorf("too many findings")
	}

	blocking := false

	for _, finding := range result.Findings {
		if strings.TrimSpace(finding.RuleID) == "" ||
			strings.TrimSpace(finding.Message) == "" ||
			strings.TrimSpace(finding.Subject) == "" {

			return fmt.Errorf(
				"incomplete finding",
			)
		}

		switch finding.Severity {
		case "error":
			blocking = true

		case "warning", "note":

		default:
			return fmt.Errorf(
				"invalid finding severity",
			)
		}
	}

	switch result.Status {
	case StatusPass:
		if blocking {
			return fmt.Errorf(
				"PASS contains blocking findings",
			)
		}

	case StatusFail:
		if !blocking {
			return fmt.Errorf(
				"FAIL contains no blocking findings",
			)
		}

	case StatusUnknown, StatusSkipped:
		if blocking {
			return fmt.Errorf(
				"unavailable stage contains blocking findings",
			)
		}

	default:
		return fmt.Errorf("invalid stage status")
	}

	return nil
}
