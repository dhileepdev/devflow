package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"example.com/devflow/internal/devdoctor/cli"
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	defer cancel()

	root := cli.NewRootCommand()

	err := root.ExecuteContext(ctx)

	if err == nil {
		return 0
	}

	var exitError *cli.ExitError

	if errors.As(err, &exitError) {
		return exitError.Code
	}

	fmt.Fprintln(os.Stderr, err)

	return 2
}
