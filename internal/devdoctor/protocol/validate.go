package protocol

import (
	"fmt"
	"regexp"
	"strings"
)

var dnsLabel = regexp.MustCompile(
	`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`,
)

func validLabel(value string) bool {
	return len(value) > 0 &&
		len(value) <= 63 &&
		dnsLabel.MatchString(value)
}

func (r Request) Validate() error {
	if r.Version != Version {
		return fmt.Errorf("unsupported protocol version")
	}

	if strings.TrimSpace(r.Target.Context) == "" ||
		len(r.Target.Context) > 253 ||
		strings.ContainsAny(
			r.Target.Context,
			"\r\n\x00",
		) {

		return fmt.Errorf("invalid context")
	}

	if !validLabel(r.Target.Namespace) {
		return fmt.Errorf("invalid namespace")
	}

	if !validLabel(r.Target.Name) {
		return fmt.Errorf("invalid workload name")
	}

	switch r.Target.Kind {
	case "deployment", "statefulset", "daemonset", "pod":
	default:
		return fmt.Errorf("unsupported workload kind")
	}

	return nil
}

func (r Response) Validate(
	request Request,
) error {
	if err := request.Validate(); err != nil {
		return err
	}

	if r.Version != Version {
		return fmt.Errorf("unsupported response version")
	}

	if r.Target != request.Target {
		return fmt.Errorf("response target mismatch")
	}

	if len(r.Evidence) > 1000 ||
		len(r.Findings) > 100 {

		return fmt.Errorf("response exceeds limits")
	}

	ids := make(map[string]struct{})

	for _, evidence := range r.Evidence {
		if strings.TrimSpace(evidence.ID) == "" ||
			strings.TrimSpace(evidence.Source) == "" ||
			strings.TrimSpace(evidence.Subject) == "" ||
			strings.TrimSpace(evidence.Signal) == "" {

			return fmt.Errorf("incomplete evidence")
		}

		if len(evidence.Value) > 4096 {
			return fmt.Errorf("evidence value exceeds limit")
		}

		if _, exists := ids[evidence.ID]; exists {
			return fmt.Errorf("duplicate evidence ID")
		}

		ids[evidence.ID] = struct{}{}
	}

	for _, finding := range r.Findings {
		if strings.TrimSpace(finding.RuleID) == "" ||
			strings.TrimSpace(finding.Title) == "" ||
			len(finding.EvidenceIDs) == 0 {

			return fmt.Errorf("incomplete finding")
		}

		switch finding.Confidence {
		case ConfidenceHigh,
			ConfidenceMedium,
			ConfidenceLow:
		default:
			return fmt.Errorf("invalid confidence")
		}

		for _, id := range finding.EvidenceIDs {
			if _, exists := ids[id]; !exists {
				return fmt.Errorf(
					"finding references missing evidence",
				)
			}
		}
	}

	switch r.Status {
	case StatusDiagnosed:
		if len(r.Findings) == 0 {
			return fmt.Errorf(
				"diagnosis requires findings",
			)
		}

	case StatusNoFindings:
		if !r.Complete || len(r.Findings) != 0 {
			return fmt.Errorf(
				"invalid no-findings response",
			)
		}

	case StatusInconclusive:
		// Partial findings may still be useful.

	default:
		return fmt.Errorf("invalid diagnostic status")
	}

	return nil
}
