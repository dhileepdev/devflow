package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"example.com/devflow/internal/shipguard/engine"

	"gopkg.in/yaml.v3"
)

const maxPolicySize = 64 << 10

func loadResourcePolicy(
	path string,
) (engine.ResourcePolicy, error) {
	policy := engine.DefaultResourcePolicy()

	if path == "" {
		return policy, nil
	}

	file, err := os.Open(path)
	if err != nil {
		return engine.ResourcePolicy{}, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return engine.ResourcePolicy{}, err
	}

	if !info.Mode().IsRegular() {
		return engine.ResourcePolicy{}, fmt.Errorf(
			"policy must be a regular file",
		)
	}

	data, err := io.ReadAll(
		io.LimitReader(file, maxPolicySize+1),
	)
	if err != nil {
		return engine.ResourcePolicy{}, err
	}

	if len(data) > maxPolicySize {
		return engine.ResourcePolicy{}, fmt.Errorf(
			"policy exceeds 64 KiB",
		)
	}

	decoder := yaml.NewDecoder(
		bytes.NewReader(data),
	)

	decoder.KnownFields(true)

	if err := decoder.Decode(&policy); err != nil {
		return engine.ResourcePolicy{}, fmt.Errorf(
			"decode resource policy: %w",
			err,
		)
	}

	var extra interface{}

	if err := decoder.Decode(&extra); err != io.EOF {
		return engine.ResourcePolicy{}, fmt.Errorf(
			"policy must contain exactly one YAML document",
		)
	}

	if err := policy.Validate(); err != nil {
		return engine.ResourcePolicy{}, err
	}

	return policy, nil
}
