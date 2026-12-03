package main

import (
	"context"
	"io"
	"os"
	"os/signal"
	"syscall"

	"example.com/devflow/internal/shipguard/cli"
)

func run(args []string, out, errOut io.Writer) int {
	return cli.Execute(
		context.Background(),
		args,
		out,
		errOut,
	)
}

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	code := cli.Execute(
		ctx,
		os.Args[1:],
		os.Stdout,
		os.Stderr,
	)

	stop()
	os.Exit(code)
}
