package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"example.com/devflow/internal/shipguard/rollout"

	corev1 "k8s.io/api/core/v1"
)

const maxInputSize = 2 << 20

type Input struct {
	Evidence rollout.Evidence `json:"evidence"`

	PodSpec corev1.PodSpec `json:"podSpec"`

	Inventory rollout.DependencyInventory `json:"inventory"`
}

func main() {
	os.Exit(run())
}

func run() int {
	path := flag.String(
		"file",
		"",
		"Rollout evidence JSON",
	)

	at := flag.String(
		"at",
		"",
		"RFC3339 replay timestamp",
	)

	maxAge := flag.Duration(
		"max-age",
		5*time.Minute,
		"Maximum evidence age",
	)

	flag.Parse()

	if *path == "" {
		fmt.Fprintln(os.Stderr, "--file required")
		return 2
	}

	file, err := os.Open(*path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	defer file.Close()

	data, err := io.ReadAll(
		io.LimitReader(file, maxInputSize+1),
	)

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	if len(data) > maxInputSize {
		fmt.Fprintln(os.Stderr, "input exceeds size limit")
		return 2
	}

	var input Input

	if err := json.Unmarshal(data, &input); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	now := time.Now()

	if *at != "" {
		now, err = time.Parse(time.RFC3339, *at)

		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}

		fmt.Fprintln(
			os.Stderr,
			"Replay mode: advisory evidence only",
		)
	}

	report := rollout.Evaluate(
		input.Evidence,
		rollout.Options{
			Now:    now,
			MaxAge: *maxAge,
		},
	)

	refs := rollout.ExtractReferences(input.PodSpec)

	findings := rollout.ValidateDependencies(
		refs,
		input.Inventory,
	)

	report.Findings = append(
		report.Findings,
		findings...,
	)

	report.Finalize()

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(report); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	switch report.Status {
	case rollout.Pass:
		return 0

	case rollout.Fail:
		return 1

	default:
		return 2
	}
}
