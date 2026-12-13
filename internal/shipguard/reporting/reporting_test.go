package reporting

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func sampleReport() Report {
	return Report{
		SchemaVersion: 1,
		ToolVersion:   "0.1.0",
		Status:        StatusComplete,
		Rules: []Rule{
			{
				ID:       "POL005",
				Name:     "Required production limits",
				Severity: SeverityError,
			},
			{
				ID:       "SG003",
				Name:     "Required resource requests",
				Severity: SeverityWarning,
			},
		},
		Findings: []Finding{
			{
				RuleID:   "POL005",
				Severity: SeverityError,
				Message:  "Memory limit is missing",
				Subject:  "Deployment/payments/api/memory-limit",
				Location: Location{
					Path: "services/payments/deployment.yaml",
					Line: 32,
				},
			},
		},
	}
}

func TestFingerprintStableAcrossLineChanges(t *testing.T) {
	input := sampleReport()

	first, err := Normalize(input)
	if err != nil {
		t.Fatal(err)
	}

	input.Findings[0].Location.Line = 100
	input.Findings[0].Message = "Updated message"

	second, err := Normalize(input)
	if err != nil {
		t.Fatal(err)
	}

	if first.Findings[0].Fingerprint !=
		second.Findings[0].Fingerprint {

		t.Fatal("finding identity changed")
	}
}

func TestDifferentSubjectsHaveDifferentFingerprints(t *testing.T) {
	input := sampleReport()

	second := input.Findings[0]
	second.Subject = "Deployment/payments/api/cpu-limit"

	input.Findings = append(input.Findings, second)

	report, err := Normalize(input)
	if err != nil {
		t.Fatal(err)
	}

	if report.Findings[0].Fingerprint ==
		report.Findings[1].Fingerprint {

		t.Fatal("different subjects share identity")
	}
}

func TestDuplicateFindings(t *testing.T) {
	input := sampleReport()

	input.Findings = append(
		input.Findings,
		input.Findings[0],
	)

	report, err := Normalize(input)
	if err != nil {
		t.Fatal(err)
	}

	if len(report.Findings) != 1 {
		t.Fatal("duplicate finding not removed")
	}
}

func TestConflictingFindingIdentity(t *testing.T) {
	input := sampleReport()

	conflict := input.Findings[0]
	conflict.Message = "Conflicting evidence"

	input.Findings = append(input.Findings, conflict)

	if _, err := Normalize(input); err == nil {
		t.Fatal("conflicting identity accepted")
	}
}

func TestInvalidSourcePaths(t *testing.T) {
	paths := []string{
		"../secrets.yaml",
		"/etc/passwd",
		"services/../deployment.yaml",
		"services\\deployment.yaml",
		"services/\ninvalid.yaml",
		"https://example.com/file",
	}

	for _, value := range paths {
		t.Run(value, func(t *testing.T) {
			input := sampleReport()
			input.Findings[0].Location.Path = value

			if _, err := Normalize(input); err == nil {
				t.Fatal("invalid source path accepted")
			}
		})
	}
}

func TestUnknownRule(t *testing.T) {
	input := sampleReport()
	input.Findings[0].RuleID = "UNKNOWN"

	if _, err := Normalize(input); err == nil {
		t.Fatal("unknown rule accepted")
	}
}

func TestInvalidSeverity(t *testing.T) {
	input := sampleReport()
	input.Findings[0].Severity = "critical"

	if _, err := Normalize(input); err == nil {
		t.Fatal("unknown severity accepted")
	}
}

func TestCallerFingerprintIgnored(t *testing.T) {
	input := sampleReport()
	input.Findings[0].Fingerprint = "forged"

	report, err := Normalize(input)
	if err != nil {
		t.Fatal(err)
	}

	if report.Findings[0].Fingerprint == "forged" {
		t.Fatal("caller fingerprint was trusted")
	}
}

func TestExitCodes(t *testing.T) {
	tests := []struct {
		name     string
		status   ExecutionStatus
		severity Severity
		want     int
	}{
		{"success", StatusComplete, "", 0},
		{"warning", StatusComplete, SeverityWarning, 0},
		{"violation", StatusComplete, SeverityError, 1},
		{"failed", StatusFailed, "", 2},
		{"partial", StatusPartial, "", 2},
		{"invalid status", "unknown", "", 2},
		{"invalid severity", StatusComplete, "unknown", 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := sampleReport()
			report.Status = tt.status

			if tt.severity == "" {
				report.Findings = nil
			} else {
				report.Findings[0].Severity = tt.severity
			}

			if got := report.ExitCode(); got != tt.want {
				t.Fatalf("got %d; want %d", got, tt.want)
			}
		})
	}
}

func TestSARIFStructure(t *testing.T) {
	var buffer bytes.Buffer

	if err := WriteSARIF(
		&buffer,
		sampleReport(),
	); err != nil {
		t.Fatal(err)
	}

	var document sarifDocument

	if err := json.Unmarshal(
		buffer.Bytes(),
		&document,
	); err != nil {
		t.Fatal(err)
	}

	if document.Version != "2.1.0" {
		t.Fatal("incorrect SARIF version")
	}

	if len(document.Runs) != 1 {
		t.Fatal("expected one analysis run")
	}

	run := document.Runs[0]

	if run.Tool.Driver.Name != "ShipGuard" {
		t.Fatal("incorrect tool name")
	}

	if len(run.Results) != 1 {
		t.Fatal("incorrect result count")
	}

	result := run.Results[0]

	if run.Tool.Driver.Rules[result.RuleIndex].ID !=
		result.RuleID {

		t.Fatal("incorrect rule index")
	}

	if result.Level != SeverityError {
		t.Fatal("incorrect severity")
	}

	if !run.Invocations[0].ExecutionSuccessful {
		t.Fatal("completed execution marked unsuccessful")
	}
}

func TestPartialExecutionSARIF(t *testing.T) {
	input := sampleReport()
	input.Status = StatusPartial

	var buffer bytes.Buffer

	if err := WriteSARIF(&buffer, input); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(
		buffer.String(),
		`"executionSuccessful": false`,
	) {
		t.Fatal("partial execution not reported")
	}
}

func TestUnknownSourceLine(t *testing.T) {
	input := sampleReport()
	input.Findings[0].Location.Line = 0

	var buffer bytes.Buffer

	if err := WriteSARIF(&buffer, input); err != nil {
		t.Fatal(err)
	}

	if strings.Contains(buffer.String(), `"region"`) {
		t.Fatal("unknown source line was fabricated")
	}
}

func TestArtifactURI(t *testing.T) {
	got := artifactURI("services/my api/a#b.yaml")
	want := "services/my%20api/a%23b.yaml"

	if got != want {
		t.Fatalf("got %q; want %q", got, want)
	}
}

func TestDeterministicSARIF(t *testing.T) {
	input := sampleReport()

	var first bytes.Buffer

	if err := WriteSARIF(&first, input); err != nil {
		t.Fatal(err)
	}

	input.Rules[0], input.Rules[1] =
		input.Rules[1], input.Rules[0]

	var second bytes.Buffer

	if err := WriteSARIF(&second, input); err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(first.Bytes(), second.Bytes()) {
		t.Fatal("SARIF output is nondeterministic")
	}
}

func BenchmarkWriteSARIF(b *testing.B) {
	input := sampleReport()

	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		var buffer bytes.Buffer

		if err := WriteSARIF(&buffer, input); err != nil {
			b.Fatal(err)
		}
	}
}
