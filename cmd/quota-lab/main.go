package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"example.com/devflow/internal/shipguard/cluster"
	"example.com/devflow/internal/shipguard/quota"

	appsv1 "k8s.io/api/apps/v1"
	"sigs.k8s.io/yaml"
)

const maxManifestSize = 2 << 20

func main() {
	os.Exit(run())
}

func run() int {
	manifestPath := flag.String(
		"file", "", "Deployment YAML",
	)

	snapshotPath := flag.String(
		"snapshot", "", "Cluster snapshot JSON",
	)

	maxAge := flag.Duration(
		"max-age",
		5*time.Minute,
		"Maximum snapshot age",
	)

	evaluationTime := flag.String(
		"at", "", "Optional RFC3339 replay time",
	)

	assumeNew := flag.Bool(
		"assume-new",
		false,
		"Treat workload as entirely new capacity",
	)

	flag.Parse()

	if *manifestPath == "" ||
		*snapshotPath == "" ||
		!*assumeNew {

		fmt.Fprintln(
			os.Stderr,
			"--file, --snapshot and --assume-new required",
		)

		return 2
	}

	now := time.Now()

	if *evaluationTime != "" {
		parsed, err := time.Parse(
			time.RFC3339,
			*evaluationTime,
		)

		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}

		now = parsed

		fmt.Fprintln(
			os.Stderr,
			"Replay mode: advisory evidence only",
		)
	}

	deployment, err := readDeployment(
		*manifestPath,
	)

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	file, err := os.Open(*snapshotPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	defer file.Close()

	snapshot, err := cluster.ReadSnapshot(file)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	replicas := int32(1)

	if deployment.Spec.Replicas != nil {
		replicas = *deployment.Spec.Replicas
	}

	report := quota.Evaluate(
		quota.Workload{
			Name:      deployment.Name,
			Namespace: deployment.Namespace,
			Replicas:  replicas,
			PodSpec:   deployment.Spec.Template.Spec,
		},
		snapshot,
		quota.Options{
			Now:    now,
			MaxAge: *maxAge,
		},
	)

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(report); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	switch report.Status {
	case quota.StatusPass:
		return 0
	case quota.StatusFail:
		return 1
	default:
		return 2
	}
}

func readDeployment(
	path string,
) (appsv1.Deployment, error) {
	var deployment appsv1.Deployment

	file, err := os.Open(path)
	if err != nil {
		return deployment, err
	}

	defer file.Close()

	data, err := io.ReadAll(
		io.LimitReader(
			file,
			maxManifestSize+1,
		),
	)

	if err != nil {
		return deployment, err
	}

	if len(data) > maxManifestSize {
		return deployment, fmt.Errorf(
			"manifest exceeds size limit",
		)
	}

	if err := yaml.UnmarshalStrict(
		data,
		&deployment,
	); err != nil {
		return deployment, err
	}

	if deployment.Kind != "Deployment" ||
		deployment.APIVersion != "apps/v1" {

		return deployment, fmt.Errorf(
			"expected apps/v1 Deployment",
		)
	}

	if deployment.Name == "" ||
		deployment.Namespace == "" {

		return deployment, fmt.Errorf(
			"explicit workload name and namespace required",
		)
	}

	return deployment, nil
}
