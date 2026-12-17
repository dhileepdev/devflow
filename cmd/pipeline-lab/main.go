package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"example.com/devflow/internal/shipguard/adapters"
	"example.com/devflow/internal/shipguard/pipeline"
	"example.com/devflow/internal/shipguard/policy"
	"example.com/devflow/internal/shipguard/provenance"
)

func main() {
	os.Exit(run())
}

func run() int {
	inputPath := flag.String(
		"file",
		"",
		"Normalized policy input",
	)

	policyPath := flag.String(
		"policy",
		"policies/shipguard/workload.rego",
		"Policy source",
	)

	profile := flag.String(
		"profile",
		"policy-only",
		"policy-only or full",
	)

	timeout := flag.Duration(
		"timeout",
		10*time.Second,
		"Validation deadline",
	)

	flag.Parse()

	if *inputPath == "" {
		return fail("--file is required")
	}

	if *timeout <= 0 ||
		*timeout > 30*time.Second {

		return fail("invalid timeout")
	}

	inputArtifact, err := captureFile(
		*inputPath,
	)

	if err != nil {
		return fail("cannot capture input artifact")
	}

	policyArtifact, err := captureFile(
		*policyPath,
	)

	if err != nil {
		return fail("cannot capture policy artifact")
	}

	if policyArtifact.Size() > 256<<10 {
		return fail("policy exceeds size limit")
	}

	decoder := json.NewDecoder(
		inputArtifact.Reader(),
	)

	decoder.DisallowUnknownFields()

	var input policy.Input

	if err := decoder.Decode(&input); err != nil {
		return fail("invalid normalized input")
	}

	var trailing any

	if err := decoder.Decode(&trailing); err != io.EOF {
		return fail("unexpected trailing input")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		*timeout,
	)

	defer cancel()

	evaluator, err := policy.NewEvaluator(
		ctx,
		policyArtifact.Bytes(),
		*timeout,
	)

	if err != nil {
		return fail("cannot prepare policy evaluator")
	}

	requirements := []pipeline.Requirement{
		{
			Name:     "policy",
			Required: true,
		},
	}

	switch *profile {
	case "policy-only":

	case "full":
		requirements = []pipeline.Requirement{
			{Name: "resources", Required: true},
			{Name: "schema", Required: true},
			{Name: "policy", Required: true},
			{Name: "quota", Required: true},
			{Name: "rollout", Required: true},
		}

	default:
		return fail("unsupported validation profile")
	}

	runner, err := pipeline.NewRunner(
		requirements,
		[]pipeline.Stage{
			adapters.PolicyStage{
				Evaluator: evaluator,
				Input:     input,
			},
		},
	)

	if err != nil {
		return fail("cannot initialize pipeline")
	}

	result, err := runner.Run(
		ctx,
		pipeline.Evidence{
			ArtifactSHA256: inputArtifact.SHA256(),
			PolicySHA256:   policyArtifact.SHA256(),
		},
	)

	if err != nil {
		return fail("pipeline execution failed")
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(result); err != nil {
		return fail("cannot write pipeline result")
	}

	return result.ExitCode()
}

func captureFile(
	filename string,
) (provenance.Artifact, error) {
	file, err := os.Open(filename)
	if err != nil {
		return provenance.Artifact{}, err
	}

	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return provenance.Artifact{}, err
	}

	if !info.Mode().IsRegular() {
		return provenance.Artifact{},
			fmt.Errorf("expected regular file")
	}

	return provenance.Capture(file)
}

func fail(message string) int {
	fmt.Fprintln(os.Stderr, message)
	return 2
}
