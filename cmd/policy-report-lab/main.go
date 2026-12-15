package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"example.com/devflow/internal/shipguard/adapters"
	"example.com/devflow/internal/shipguard/policy"
	"example.com/devflow/internal/shipguard/reporting"
)

const (
	maxInputSize  = 4 << 20
	maxPolicySize = 256 << 10
)

func main() {
	os.Exit(run())
}

func run() int {
	inputPath := flag.String(
		"file",
		"",
		"Normalized workload input",
	)

	policyPath := flag.String(
		"policy",
		"policies/shipguard/workload.rego",
		"Trusted Rego policy",
	)

	sourcePath := flag.String(
		"source",
		"",
		"Repository-relative source artifact",
	)

	outputDir := flag.String(
		"output-dir",
		"reports",
		"Report output directory",
	)

	toolVersion := flag.String(
		"version",
		"0.1.0",
		"ShipGuard version",
	)

	timeout := flag.Duration(
		"timeout",
		10*time.Second,
		"Evaluation timeout",
	)

	flag.Parse()

	if *inputPath == "" || *sourcePath == "" {
		return fail(
			"--file and --source are required",
		)
	}

	if *timeout <= 0 ||
		*timeout > 30*time.Second {

		return fail("invalid timeout")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		*timeout,
	)

	defer cancel()

	input, err := loadInput(*inputPath)
	if err != nil {
		return fail("invalid workload input")
	}

	source, err := readBounded(
		*policyPath,
		maxPolicySize,
	)

	if err != nil {
		return fail("cannot load policy")
	}

	evaluator, err := policy.NewEvaluator(
		ctx,
		source,
		*timeout,
	)

	if err != nil {
		return fail("cannot prepare policy evaluator")
	}

	decision := evaluator.Evaluate(
		ctx,
		input,
	)

	report, err := adapters.PolicyReport(
		input,
		decision,
		adapters.PolicyOptions{
			ToolVersion: *toolVersion,
			SourcePath:  *sourcePath,
		},
	)

	if err != nil {
		return fail("cannot normalize policy decision")
	}

	if err := os.MkdirAll(
		*outputDir,
		0700,
	); err != nil {
		return fail("cannot create report directory")
	}

	jsonPath := filepath.Join(
		*outputDir,
		"shipguard.json",
	)

	sarifPath := filepath.Join(
		*outputDir,
		"shipguard.sarif",
	)

	if err := writeAtomic(
		jsonPath,
		func(writer io.Writer) error {
			return reporting.WriteJSON(
				writer,
				report,
			)
		},
	); err != nil {
		return fail("cannot write JSON report")
	}

	if err := writeAtomic(
		sarifPath,
		func(writer io.Writer) error {
			return reporting.WriteSARIF(
				writer,
				report,
			)
		},
	); err != nil {
		return fail("cannot write SARIF report")
	}

	summary := report.Summary()

	fmt.Fprintf(
		os.Stderr,
		"status=%s errors=%d warnings=%d notes=%d\n",
		report.Status,
		summary.Errors,
		summary.Warnings,
		summary.Notes,
	)

	return report.ExitCode()
}

func fail(message string) int {
	fmt.Fprintln(os.Stderr, message)
	return 2
}

func readBounded(
	filename string,
	limit int64,
) ([]byte, error) {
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
		info.Size() > limit {

		return nil, fmt.Errorf(
			"invalid or oversized file",
		)
	}

	data, err := io.ReadAll(
		io.LimitReader(file, limit+1),
	)

	if err != nil {
		return nil, err
	}

	if int64(len(data)) > limit {
		return nil, fmt.Errorf(
			"file exceeds size limit",
		)
	}

	return data, nil
}

func loadInput(
	filename string,
) (policy.Input, error) {
	data, err := readBounded(
		filename,
		maxInputSize,
	)

	if err != nil {
		return policy.Input{}, err
	}

	decoder := json.NewDecoder(
		bytes.NewReader(data),
	)

	decoder.DisallowUnknownFields()

	var input policy.Input

	if err := decoder.Decode(&input); err != nil {
		return policy.Input{}, err
	}

	var trailing any

	if err := decoder.Decode(&trailing); err != io.EOF {
		return policy.Input{}, fmt.Errorf(
			"unexpected trailing JSON content",
		)
	}

	return input, nil
}

func writeAtomic(
	filename string,
	write func(io.Writer) error,
) error {
	file, err := os.CreateTemp(
		filepath.Dir(filename),
		".shipguard-*",
	)

	if err != nil {
		return err
	}

	name := file.Name()

	defer os.Remove(name)
	defer file.Close()

	if err := write(file); err != nil {
		return err
	}

	if err := file.Sync(); err != nil {
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	return os.Rename(name, filename)
}
