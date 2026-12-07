package executil

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"time"
)

const DefaultOutputLimit = 4 << 20

var ErrOutputLimit = errors.New(
	"command output limit exceeded",
)

type Request struct {
	Name    string
	Args    []string
	Stdin   []byte
	Timeout time.Duration
}

type Result struct {
	Stdout   []byte
	Stderr   []byte
	ExitCode int
}

type Runner interface {
	Run(
		ctx context.Context,
		req Request,
	) (Result, error)
}

type OSRunner struct {
	MaxOutputBytes int
}

type limitedBuffer struct {
	buffer bytes.Buffer
	limit  int
}

func (b *limitedBuffer) Write(
	p []byte,
) (int, error) {
	remaining := b.limit - b.buffer.Len()

	if len(p) > remaining {
		n, _ := b.buffer.Write(p[:remaining])
		return n, ErrOutputLimit
	}

	return b.buffer.Write(p)
}

var _ io.Writer = (*limitedBuffer)(nil)
var _ Runner = OSRunner{}

func (r OSRunner) Run(
	ctx context.Context,
	req Request,
) (Result, error) {
	result := Result{ExitCode: -1}

	if req.Name == "" {
		return result, fmt.Errorf(
			"command name is required",
		)
	}

	if req.Timeout <= 0 {
		return result, fmt.Errorf(
			"positive command timeout is required",
		)
	}

	limit := r.MaxOutputBytes
	if limit <= 0 {
		limit = DefaultOutputLimit
	}

	ctx, cancel := context.WithTimeout(
		ctx,
		req.Timeout,
	)
	defer cancel()

	cmd := exec.CommandContext(
		ctx,
		req.Name,
		req.Args...,
	)

	cmd.WaitDelay = 2 * time.Second

	stdout := &limitedBuffer{limit: limit}
	stderr := &limitedBuffer{limit: limit}

	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.Stdin = bytes.NewReader(req.Stdin)

	err := cmd.Run()

	result.Stdout = stdout.buffer.Bytes()
	result.Stderr = stderr.buffer.Bytes()

	if ctx.Err() != nil {
		return result, ctx.Err()
	}

	if err == nil {
		result.ExitCode = 0
		return result, nil
	}

	if errors.Is(err, ErrOutputLimit) {
		return result, ErrOutputLimit
	}

	var exitErr *exec.ExitError

	if errors.As(err, &exitErr) {
		result.ExitCode = exitErr.ExitCode()
		return result, nil
	}

	return result, fmt.Errorf(
		"execute %s: %w",
		req.Name,
		err,
	)
}
