package executil

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestOSRunnerSuccess(t *testing.T) {
	runner := OSRunner{}

	result, err := runner.Run(
		context.Background(),
		Request{
			Name:    "/bin/echo",
			Args:    []string{"shipguard"},
			Timeout: time.Second,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.ExitCode != 0 {
		t.Fatalf(
			"exit code: %d",
			result.ExitCode,
		)
	}

	if string(result.Stdout) != "shipguard\n" {
		t.Fatal("unexpected stdout")
	}
}

func TestOSRunnerTimeout(t *testing.T) {
	runner := OSRunner{}

	_, err := runner.Run(
		context.Background(),
		Request{
			Name:    "/bin/sleep",
			Args:    []string{"5"},
			Timeout: 50 * time.Millisecond,
		},
	)

	if !errors.Is(
		err,
		context.DeadlineExceeded,
	) {
		t.Fatalf(
			"expected timeout, got %v",
			err,
		)
	}
}

func TestOSRunnerNonZeroExit(t *testing.T) {
	runner := OSRunner{}

	result, err := runner.Run(
		context.Background(),
		Request{
			Name:    "/usr/bin/false",
			Timeout: time.Second,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.ExitCode == 0 {
		t.Fatal("expected nonzero exit")
	}
}

func TestLimitedBuffer(t *testing.T) {
	buffer := limitedBuffer{limit: 4}

	n, err := buffer.Write(
		[]byte("shipguard"),
	)

	if n != 4 {
		t.Fatalf("unexpected write count: %d", n)
	}

	if !errors.Is(err, ErrOutputLimit) {
		t.Fatal("expected output limit error")
	}

	if buffer.buffer.String() != "ship" {
		t.Fatal("incorrect bounded output")
	}
}
