package backend

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"example.com/devflow/internal/devdoctor/protocol"
)

const fixtureJSON = `{
  "version": "devdoctor/v1alpha1",
  "target": {
    "context": "development",
    "namespace": "payments",
    "kind": "deployment",
    "name": "payments-api"
  },
  "status": "NO_FINDINGS",
  "complete": true,
  "evidence": [],
  "findings": []
}`

func request() protocol.Request {
	return protocol.Request{
		Version: protocol.Version,
		Target: protocol.Target{
			Context:   "development",
			Namespace: "payments",
			Kind:      "deployment",
			Name:      "payments-api",
		},
	}
}

func writeFixture(
	t *testing.T,
	content string,
) string {
	t.Helper()

	path := filepath.Join(
		t.TempDir(),
		"fixture.json",
	)

	if err := os.WriteFile(
		path,
		[]byte(content),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	return path
}

func TestFixtureSuccess(t *testing.T) {
	source := Fixture{
		Path: writeFixture(t, fixtureJSON),
	}

	response, err := source.Diagnose(
		context.Background(),
		request(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if response.Status != protocol.StatusNoFindings {
		t.Fatal("unexpected response")
	}
}

func TestInvalidFixtures(t *testing.T) {
	tests := []string{
		`{`,
		fixtureJSON + `{}`,
		fixtureJSON + `invalid`,
		`{"unexpected":true}`,
	}

	for _, content := range tests {
		source := Fixture{
			Path: writeFixture(t, content),
		}

		if _, err := source.Diagnose(
			context.Background(),
			request(),
		); err == nil {
			t.Fatal("invalid fixture accepted")
		}
	}
}

func TestOversizedFixture(t *testing.T) {
	source := Fixture{
		Path: writeFixture(
			t,
			string(make([]byte, MaxFixtureBytes+1)),
		),
	}

	if _, err := source.Diagnose(
		context.Background(),
		request(),
	); err == nil {
		t.Fatal("oversized fixture accepted")
	}
}

func TestCancelledRequest(t *testing.T) {
	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	source := Fixture{
		Path: writeFixture(t, fixtureJSON),
	}

	if _, err := source.Diagnose(
		ctx,
		request(),
	); err == nil {
		t.Fatal("cancelled request accepted")
	}
}

func TestTargetMismatch(t *testing.T) {
	source := Fixture{
		Path: writeFixture(t, fixtureJSON),
	}

	input := request()
	input.Target.Namespace = "production"

	if _, err := source.Diagnose(
		context.Background(),
		input,
	); err == nil {
		t.Fatal("mismatched target accepted")
	}
}
