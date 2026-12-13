package reporting

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"path"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

func validSeverity(s Severity) bool {
	switch s {
	case SeverityError, SeverityWarning, SeverityNote:
		return true
	default:
		return false
	}
}

func validPath(value string) bool {
	if value == "" ||
		value == "." ||
		value == ".." ||
		strings.HasPrefix(value, "/") ||
		strings.HasPrefix(value, "../") ||
		strings.Contains(value, "\\") ||
		strings.Contains(value, ":") ||
		!utf8.ValidString(value) {

		return false
	}

	if path.Clean(value) != value {
		return false
	}

	for _, r := range value {
		if unicode.IsControl(r) {
			return false
		}
	}

	return true
}

func validIdentity(value string) bool {
	if strings.TrimSpace(value) == "" {
		return false
	}

	for _, r := range value {
		if unicode.IsControl(r) {
			return false
		}
	}

	return utf8.ValidString(value)
}

func validHelpURI(value string) bool {
	if value == "" {
		return true
	}

	u, err := url.Parse(value)

	return err == nil &&
		u.Scheme == "https" &&
		u.Host != "" &&
		u.User == nil
}

func fingerprint(f Finding) string {
	identity := strings.Join(
		[]string{
			"shipguard-finding-v1",
			f.RuleID,
			f.Subject,
			f.Location.Path,
		},
		"\x00",
	)

	sum := sha256.Sum256([]byte(identity))

	return hex.EncodeToString(sum[:])
}

func Normalize(input Report) (Report, error) {
	if input.SchemaVersion != 1 {
		return Report{}, fmt.Errorf(
			"unsupported report schema version",
		)
	}

	if !validIdentity(input.ToolVersion) {
		return Report{}, fmt.Errorf(
			"missing or invalid tool version",
		)
	}

	switch input.Status {
	case StatusComplete, StatusFailed, StatusPartial:
	default:
		return Report{}, fmt.Errorf(
			"invalid execution status",
		)
	}

	output := input

	output.Rules = make([]Rule, 0, len(input.Rules))
	output.Findings = make(
		[]Finding,
		0,
		len(input.Findings),
	)

	rules := make(map[string]Rule)

	for _, rule := range input.Rules {
		if !validIdentity(rule.ID) ||
			!validIdentity(rule.Name) ||
			!validSeverity(rule.Severity) ||
			!validHelpURI(rule.HelpURI) {

			return Report{}, fmt.Errorf(
				"invalid rule definition: %q",
				rule.ID,
			)
		}

		if _, exists := rules[rule.ID]; exists {
			return Report{}, fmt.Errorf(
				"duplicate rule: %s",
				rule.ID,
			)
		}

		rules[rule.ID] = rule
		output.Rules = append(output.Rules, rule)
	}

	seen := make(map[string]Finding)

	for _, finding := range input.Findings {
		if _, exists := rules[finding.RuleID]; !exists {
			return Report{}, fmt.Errorf(
				"unknown finding rule: %s",
				finding.RuleID,
			)
		}

		if !validSeverity(finding.Severity) ||
			!validIdentity(finding.Subject) ||
			strings.TrimSpace(finding.Message) == "" {

			return Report{}, fmt.Errorf(
				"invalid finding: %s",
				finding.RuleID,
			)
		}

		if !validPath(finding.Location.Path) {
			return Report{}, fmt.Errorf(
				"invalid source path: %q",
				finding.Location.Path,
			)
		}

		if finding.Location.Line < 0 ||
			finding.Location.Column < 0 ||
			(finding.Location.Column > 0 &&
				finding.Location.Line == 0) {

			return Report{}, fmt.Errorf(
				"invalid source location",
			)
		}

		// Never trust a caller-supplied fingerprint.
		finding.Fingerprint = fingerprint(finding)

		if previous, exists := seen[finding.Fingerprint]; exists {
			if previous != finding {
				return Report{}, fmt.Errorf(
					"conflicting finding identity: %s",
					finding.Fingerprint,
				)
			}

			continue
		}

		seen[finding.Fingerprint] = finding
		output.Findings = append(output.Findings, finding)
	}

	sort.Slice(output.Rules, func(i, j int) bool {
		return output.Rules[i].ID <
			output.Rules[j].ID
	})

	sort.Slice(output.Findings, func(i, j int) bool {
		a := output.Findings[i]
		b := output.Findings[j]

		if a.RuleID != b.RuleID {
			return a.RuleID < b.RuleID
		}

		if a.Location.Path != b.Location.Path {
			return a.Location.Path < b.Location.Path
		}

		return a.Subject < b.Subject
	})

	return output, nil
}
