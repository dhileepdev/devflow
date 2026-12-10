package cluster

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

const MaxSnapshotSize = 4 << 20

func (s Snapshot) Validate() error {
	if s.SchemaVersion != SnapshotVersion {
		return fmt.Errorf(
			"unsupported snapshot schema version: %d",
			s.SchemaVersion,
		)
	}

	if strings.TrimSpace(s.Context) == "" ||
		strings.TrimSpace(s.Namespace) == "" {
		return fmt.Errorf(
			"snapshot context and namespace are required",
		)
	}

	if s.StartedAt.IsZero() ||
		s.CompletedAt.IsZero() {
		return fmt.Errorf(
			"snapshot timestamps are required",
		)
	}

	if s.CompletedAt.Before(s.StartedAt) {
		return fmt.Errorf(
			"invalid snapshot capture interval",
		)
	}

	if s.Quotas == nil || s.Limits == nil {
		return fmt.Errorf(
			"snapshot collection evidence is incomplete",
		)
	}

	if len(s.Quotas) > MaxObjectsPerKind ||
		len(s.Limits) > MaxObjectsPerKind {
		return fmt.Errorf(
			"snapshot exceeds object limit",
		)
	}

	return nil
}

func WriteSnapshot(
	writer io.Writer,
	snapshot Snapshot,
) error {
	if err := snapshot.Validate(); err != nil {
		return err
	}

	data, err := json.MarshalIndent(
		snapshot,
		"",
		"  ",
	)

	if err != nil {
		return fmt.Errorf(
			"encode snapshot: %w",
			err,
		)
	}

	data = append(data, '\n')

	if len(data) > MaxSnapshotSize {
		return fmt.Errorf(
			"snapshot exceeds size limit",
		)
	}

	n, err := writer.Write(data)
	if err != nil {
		return err
	}

	if n != len(data) {
		return io.ErrShortWrite
	}

	return nil
}

func ReadSnapshot(
	reader io.Reader,
) (Snapshot, error) {
	var snapshot Snapshot

	data, err := io.ReadAll(
		io.LimitReader(
			reader,
			MaxSnapshotSize+1,
		),
	)

	if err != nil {
		return snapshot, err
	}

	if len(data) > MaxSnapshotSize {
		return snapshot, fmt.Errorf(
			"snapshot exceeds size limit",
		)
	}

	decoder := json.NewDecoder(
		bytes.NewReader(data),
	)

	decoder.DisallowUnknownFields()

	if err := decoder.Decode(
		&snapshot,
	); err != nil {
		return Snapshot{}, fmt.Errorf(
			"decode snapshot: %w",
			err,
		)
	}

	var extra interface{}

	if err := decoder.Decode(&extra); err != io.EOF {
		return Snapshot{}, fmt.Errorf(
			"snapshot must contain one JSON document",
		)
	}

	if err := snapshot.Validate(); err != nil {
		return Snapshot{}, err
	}

	return snapshot, nil
}
