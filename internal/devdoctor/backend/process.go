package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"example.com/devflow/internal/devdoctor/protocol"
)

const (
	DefaultTimeout = 15 * time.Second
	MaxTimeout     = 2 * time.Minute

	MaxStdoutBytes = 1 << 20
	MaxStderrBytes = 64 << 10
)

var (
	ErrBackendTimeout = errors.New(
		"diagnostic backend timed out",
	)

	ErrBackendOutput = errors.New(
		"diagnostic backend output exceeded limit",
	)

	ErrBackendExecution = errors.New(
		"diagnostic backend execution failed",
	)

	ErrBackendProtocol = errors.New(
		"invalid diagnostic backend response",
	)
)

type Process struct {
	Executable string
	Args       []string
	Timeout    time.Duration
}

func (p Process) Diagnose(
	ctx context.Context,
	request protocol.Request,
) (protocol.Response, error) {
	var empty protocol.Response

	if err := request.Validate(); err != nil {
		return empty, err
	}

	if err := ctx.Err(); err != nil {
		return empty, err
	}

	if !filepath.IsAbs(p.Executable) {
		return empty, fmt.Errorf(
			"backend executable must use an absolute path",
		)
	}

	timeout := p.Timeout

	if timeout == 0 {
		timeout = DefaultTimeout
	}

	if timeout < 0 || timeout > MaxTimeout {
		return empty, fmt.Errorf(
			"invalid backend timeout",
		)
	}

	payload, err := json.Marshal(request)
	if err != nil {
		return empty, err
	}

	runCtx, cancel := context.WithTimeout(
		ctx,
		timeout,
	)

	defer cancel()

	stdout := newBoundedBuffer(MaxStdoutBytes)
	stderr := newBoundedBuffer(MaxStderrBytes)

	cmd := exec.CommandContext(
		runCtx,
		p.Executable,
		p.Args...,
	)

	cmd.Stdin = bytes.NewReader(payload)
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	// Do not inherit application credentials.
	cmd.Env = []string{
		"PATH=/usr/bin:/bin",
		"LANG=C",
		"PYTHONIOENCODING=utf-8",
	}

	// Use a separate process group so ordinary
	// descendants can be cancelled together.
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}

	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return os.ErrProcessDone
		}

		err := syscall.Kill(
			-cmd.Process.Pid,
			syscall.SIGKILL,
		)

		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}

		return err
	}

	// Bound waits caused by inherited open pipes.
	cmd.WaitDelay = 2 * time.Second

	err = cmd.Run()

	if ctx.Err() != nil {
		return empty, ctx.Err()
	}

	if errors.Is(
		runCtx.Err(),
		context.DeadlineExceeded,
	) {
		return empty, ErrBackendTimeout
	}

	if stdout.Overflowed() ||
		stderr.Overflowed() {

		return empty, ErrBackendOutput
	}

	if err != nil {
		return empty, ErrBackendExecution
	}

	var response protocol.Response

	decoder := json.NewDecoder(
		bytes.NewReader(stdout.Bytes()),
	)

	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&response); err != nil {
		return empty, ErrBackendProtocol
	}

	var trailing any

	if err := decoder.Decode(&trailing); err != io.EOF {
		return empty, ErrBackendProtocol
	}

	if err := response.Validate(request); err != nil {
		return empty, fmt.Errorf(
			"%w: %v",
			ErrBackendProtocol,
			err,
		)
	}

	return response, nil
}
