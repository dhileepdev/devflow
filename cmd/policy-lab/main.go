package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"example.com/devflow/internal/shipguard/policy"
)

const maxInputSize = 2 * 1024 * 1024

func readBounded(
	path string,
	limit int64,
) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	defer file.Close()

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

func main() {
	os.Exit(run())
}

func run() int {
	inputPath := flag.String(
		"file",
		"",
		"Normalized workload JSON",
	)

	policyPath := flag.String(
		"policy",
		"policies/shipguard/workload.rego",
		"Trusted Rego policy",
	)

	timeout := flag.Duration(
		"timeout",
		5*time.Second,
		"Policy evaluation timeout",
	)

	flag.Parse()

	if *inputPath == "" {
		fmt.Fprintln(os.Stderr, "--file required")
		return 2
	}

	source, err := readBounded(
		*policyPath,
		256*1024,
	)

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	data, err := readBounded(
		*inputPath,
		maxInputSize,
	)

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	decoder := json.NewDecoder(
		bytes.NewReader(data),
	)

	decoder.DisallowUnknownFields()

	var input policy.Input

	if err := decoder.Decode(&input); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	var trailing any

	if err := decoder.Decode(&trailing); err != io.EOF {
		fmt.Fprintln(
			os.Stderr,
			"unexpected trailing input",
		)
		return 2
	}

	evaluator, err := policy.NewEvaluator(
		context.Background(),
		source,
		*timeout,
	)

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	result := evaluator.Evaluate(
		context.Background(),
		input,
	)

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(result); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	switch result.Status {
	case policy.Pass:
		return 0

	case policy.Fail:
		return 1

	default:
		return 2
	}
}
