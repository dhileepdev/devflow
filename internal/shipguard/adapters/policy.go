package adapters

import (
	"fmt"
	"sort"
	"strings"

	"example.com/devflow/internal/shipguard/policy"
	"example.com/devflow/internal/shipguard/reporting"
)

type PolicyOptions struct {
	ToolVersion string
	SourcePath  string
}

var policyRules = map[string]string{
	"POL001": "Approved image registry",
	"POL002": "Privileged containers prohibited",
	"POL003": "Required ownership metadata",
	"POL004": "Required resource requests",
	"POL005": "Required production resource limits",
	"POL006": "Non-root container execution",
	"POL007": "Pinned image digest",
}

func PolicyReport(
	input policy.Input,
	decision policy.Decision,
	options PolicyOptions,
) (reporting.Report, error) {
	report := reporting.Report{
		SchemaVersion: 1,
		ToolVersion:   options.ToolVersion,
		Status:        reporting.StatusComplete,
		Rules:         make([]reporting.Rule, 0),
		Findings:      make([]reporting.Finding, 0),
	}

	if strings.TrimSpace(options.SourcePath) == "" {
		return reporting.Report{}, fmt.Errorf(
			"source path is required",
		)
	}

	switch string(decision.Status) {
	case "PASS":
		if len(decision.Violations) != 0 {
			return reporting.Report{}, fmt.Errorf(
				"PASS decision contains violations",
			)
		}

	case "FAIL":
		if len(decision.Violations) == 0 {
			return reporting.Report{}, fmt.Errorf(
				"FAIL decision has no violations",
			)
		}

	case "UNKNOWN":
		report.Status = reporting.StatusFailed

	default:
		return reporting.Report{}, fmt.Errorf(
			"unsupported policy decision status",
		)
	}

	workload := input.Workload

	if workload.Kind == "" ||
		workload.Name == "" ||
		workload.Namespace == "" {

		return reporting.Report{}, fmt.Errorf(
			"incomplete workload identity",
		)
	}

	containers := make(map[string]bool)

	for _, container := range workload.Containers {
		if container.Name == "" ||
			containers[container.Name] {

			return reporting.Report{}, fmt.Errorf(
				"invalid container identity",
			)
		}

		containers[container.Name] = true
	}

	usedRules := make(map[string]bool)
	hasBlockingViolation := false

	for _, violation := range decision.Violations {
		name, exists := policyRules[violation.ID]

		if !exists {
			return reporting.Report{}, fmt.Errorf(
				"unknown policy rule: %s",
				violation.ID,
			)
		}

		severity, err := mapSeverity(
			violation.Severity,
		)

		if err != nil {
			return reporting.Report{}, err
		}

		if severity == reporting.SeverityError {
			hasBlockingViolation = true
		}

		if violation.Container != "" &&
			!containers[violation.Container] {

			return reporting.Report{}, fmt.Errorf(
				"violation references unknown container",
			)
		}

		subject, err := policySubject(
			input,
			violation,
		)

		if err != nil {
			return reporting.Report{}, err
		}

		if !usedRules[violation.ID] {
			report.Rules = append(
				report.Rules,
				reporting.Rule{
					ID:       violation.ID,
					Name:     name,
					Severity: reporting.SeverityError,
				},
			)

			usedRules[violation.ID] = true
		}

		report.Findings = append(
			report.Findings,
			reporting.Finding{
				RuleID:   violation.ID,
				Severity: severity,
				Message:  violation.Message,
				Subject:  subject,
				Location: reporting.Location{
					Path: options.SourcePath,
				},
			},
		)
	}

	if string(decision.Status) == "FAIL" &&
		!hasBlockingViolation {

		return reporting.Report{}, fmt.Errorf(
			"FAIL decision has no blocking violation",
		)
	}

	sort.Slice(report.Rules, func(i, j int) bool {
		return report.Rules[i].ID <
			report.Rules[j].ID
	})

	return reporting.Normalize(report)
}

func mapSeverity(
	value string,
) (reporting.Severity, error) {
	switch value {
	case "error":
		return reporting.SeverityError, nil

	case "warning":
		return reporting.SeverityWarning, nil

	case "note":
		return reporting.SeverityNote, nil

	default:
		return "", fmt.Errorf(
			"unsupported policy severity",
		)
	}
}

func policySubject(
	input policy.Input,
	violation policy.Violation,
) (string, error) {
	container := violation.Container

	if container == "" {
		container = "_workload"
	}

	property := violation.ID

	// Compatibility bridge for the existing
	// POL004 and POL005 message-based contract.
	if violation.ID == "POL004" ||
		violation.ID == "POL005" {

		message := strings.ToLower(
			violation.Message,
		)

		fields := strings.FieldsFunc(
			message,
			func(r rune) bool {
				return !(r >= 'a' && r <= 'z')
			},
		)

		cpu := false
		memory := false

		for _, field := range fields {
			switch field {
			case "cpu":
				cpu = true

			case "memory":
				memory = true
			}
		}

		switch {
		case cpu && !memory:
			property += "/cpu"

		case memory && !cpu:
			property += "/memory"

		default:
			return "", fmt.Errorf(
				"ambiguous resource violation identity",
			)
		}
	}

	return strings.Join(
		[]string{
			input.Workload.Kind,
			input.Workload.Namespace,
			input.Workload.Name,
			container,
			property,
		},
		"/",
	), nil
}
