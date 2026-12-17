package provenance

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"strings"
	"testing"
)

func TestCaptureDigest(t *testing.T) {
	content := "kind: Deployment\n"

	artifact, err := Capture(
		strings.NewReader(content),
	)

	if err != nil {
		t.Fatal(err)
	}

	expected := sha256.Sum256(
		[]byte(content),
	)

	if artifact.SHA256() !=
		hex.EncodeToString(expected[:]) {

		t.Fatal("incorrect artifact digest")
	}
}

func TestArtifactIsolation(t *testing.T) {
	artifact, err := Capture(
		strings.NewReader("original"),
	)

	if err != nil {
		t.Fatal(err)
	}

	data := artifact.Bytes()
	data[0] = 'X'

	actual, err := io.ReadAll(
		artifact.Reader(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if string(actual) != "original" {
		t.Fatal("artifact mutated")
	}
}

func TestIndependentReaders(t *testing.T) {
	artifact, err := Capture(
		strings.NewReader("manifest"),
	)

	if err != nil {
		t.Fatal(err)
	}

	first, _ := io.ReadAll(artifact.Reader())
	second, _ := io.ReadAll(artifact.Reader())

	if !bytes.Equal(first, second) {
		t.Fatal("reader state was shared")
	}
}

func TestEmptyArtifact(t *testing.T) {
	_, err := Capture(
		strings.NewReader(""),
	)

	if err == nil {
		t.Fatal("empty artifact accepted")
	}
}

func TestOversizedArtifact(t *testing.T) {
	_, err := Capture(
		bytes.NewReader(
			make([]byte, MaxArtifactBytes+1),
		),
	)

	if err == nil {
		t.Fatal("oversized artifact accepted")
	}
}

func TestDigestChangesWithContent(t *testing.T) {
	first, err := Capture(
		strings.NewReader("version: 1"),
	)

	if err != nil {
		t.Fatal(err)
	}

	second, err := Capture(
		strings.NewReader("version: 2"),
	)

	if err != nil {
		t.Fatal(err)
	}

	if first.SHA256() == second.SHA256() {
		t.Fatal("different content has same digest")
	}
}
