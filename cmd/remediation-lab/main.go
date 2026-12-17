package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"example.com/devflow/internal/shipguard/remediation"
)

const maxInputBytes = 1 << 20

type demoProvider struct {
	mode string
}

func (p demoProvider) Suggest(
	ctx context.Context,
	request remediation.ProviderRequest,
) (remediation.ProviderResponse, error) {
	switch p.mode {
	case "error":
		return remediation.ProviderResponse{},
			errors.New("simulated provider failure")

	case "timeout":
		<-ctx.Done()

		return remediation.ProviderResponse{},
			ctx.Err()
	}

	response := remediation.ProviderResponse{
		SchemaVersion: 1,
		Suggestions:   make([]remediation.Guidance, 0),
	}

	for _, ruleID := range request.RuleIDs {
		response.Suggestions = append(
			response.Suggestions,
			remediation.Guidance{
				RuleID:      ruleID,
				Explanation: "Simulated additional remediation guidance.",
				Actions: []string{
					"Review the affected configuration.",
					"Apply a reviewed correction in a development environment.",
				},
				Verification: "Repeat deterministic validation.",
			},
		)
	}

	if p.mode == "invalid" &&
		len(response.Suggestions) > 0 {

		response.Suggestions[0].RuleID =
			"UNRECOGNIZED"
	}

	return response, nil
}

func main() {
	os.Exit(run())
}

func run() int {
	filename := flag.String(
		"file",
		"",
		"Input findings JSON",
	)

	mode := flag.String(
		"provider",
		"disabled",
		"disabled, demo, error, timeout, invalid",
	)

	timeout := flag.Duration(
		"timeout",
		2*time.Second,
		"Provider timeout",
	)

	flag.Parse()

	if *filename == "" {
		return fail("--file is required")
	}

	if *timeout <= 0 ||
		*timeout > 30*time.Second {

		return fail("invalid timeout")
	}

	switch *mode {
	case "disabled", "demo", "error",
		"timeout", "invalid":
	default:
		return fail("unsupported provider mode")
	}

	findings, err := loadFindings(*filename)
	if err != nil {
		return fail("cannot load findings")
	}

	advisor := remediation.Advisor{
		Enabled: *mode != "disabled",
		Timeout: *timeout,
	}

	if advisor.Enabled {
		advisor.Provider = demoProvider{
			mode: *mode,
		}
	}

	result, err := advisor.Advise(
		context.Background(),
		findings,
	)

	if err != nil {
		return fail("cannot generate remediation")
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(result); err != nil {
		return fail("cannot write remediation output")
	}

	return 0
}

func loadFindings(
	filename string,
) ([]remediation.Finding, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}

	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return nil, err
	}

	if !info.Mode().IsRegular() ||
		info.Size() > maxInputBytes {

		return nil, errors.New("invalid input file")
	}

	reader := &io.LimitedReader{
		R: file,
		N: maxInputBytes + 1,
	}

	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()

	var findings []remediation.Finding

	if err := decoder.Decode(&findings); err != nil {
		return nil, err
	}

	if findings == nil {
		return nil, errors.New(
			"expected findings array",
		)
	}

	var trailing any

	if err := decoder.Decode(&trailing); err != io.EOF {
		return nil, errors.New(
			"unexpected trailing JSON",
		)
	}

	if reader.N <= 0 {
		return nil, errors.New(
			"input exceeds size limit",
		)
	}

	return findings, nil
}

func fail(message string) int {
	fmt.Fprintln(os.Stderr, message)
	return 2
}
