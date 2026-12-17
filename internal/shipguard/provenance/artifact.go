package provenance

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
)

const MaxArtifactBytes = 16 << 20

type Artifact struct {
	content []byte
	digest  string
}

func Capture(
	reader io.Reader,
) (Artifact, error) {
	data, err := io.ReadAll(
		io.LimitReader(
			reader,
			MaxArtifactBytes+1,
		),
	)

	if err != nil {
		return Artifact{}, err
	}

	if len(data) == 0 {
		return Artifact{}, fmt.Errorf(
			"empty artifact",
		)
	}

	if len(data) > MaxArtifactBytes {
		return Artifact{}, fmt.Errorf(
			"artifact exceeds size limit",
		)
	}

	digest := sha256.Sum256(data)

	return Artifact{
		content: data,
		digest:  hex.EncodeToString(digest[:]),
	}, nil
}

func (a Artifact) SHA256() string {
	return a.digest
}

func (a Artifact) Size() int {
	return len(a.content)
}

func (a Artifact) Reader() io.Reader {
	return bytes.NewReader(a.content)
}

func (a Artifact) Bytes() []byte {
	return append(
		[]byte(nil),
		a.content...,
	)
}
