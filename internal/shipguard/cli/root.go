package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"example.com/devflow/internal/platform/config"

	"github.com/spf13/cobra"
)

type ExitError struct {
	Code int
}

func (e *ExitError) Error() string {
	return fmt.Sprintf("exit status %d", e.Code)
}

type Options struct {
	ConfigPath  string
	Environment string
	LogLevel    string
	LogFormat   string
	Namespace   string
	Output      string
	Timeout     string
}

func NewRoot(out, errOut io.Writer) *cobra.Command {
	opts := &Options{}

	root := &cobra.Command{
		Use:           "shipguard",
		Short:         "Intelligent deployment validation",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	root.SetOut(out)
	root.SetErr(errOut)

	flags := root.PersistentFlags()

	flags.StringVar(
		&opts.ConfigPath, "config", "",
		"Configuration file",
	)
	flags.StringVar(
		&opts.Environment, "env", "",
		"Target environment",
	)
	flags.StringVar(
		&opts.LogLevel, "log-level", "",
		"Logging level",
	)
	flags.StringVar(
		&opts.LogFormat, "log-format", "",
		"Logging format",
	)
	flags.StringVar(
		&opts.Namespace, "namespace", "",
		"Target namespace",
	)
	flags.StringVar(
		&opts.Output, "output", "",
		"Report format",
	)
	flags.StringVar(
		&opts.Timeout, "timeout", "",
		"Execution timeout",
	)

	root.AddCommand(
		newCheckCommand(opts),
		newConfigCommand(opts),
		newVersionCommand(),
		newRulesCommand(),
		newSnapshotCommand(),
	)

	return root
}

func (o *Options) Resolve(
	cmd *cobra.Command,
) (config.Resolved, error) {
	path := o.ConfigPath

	if !cmd.Flags().Changed("config") {
		path = os.Getenv("SHIPGUARD_CONFIG")

		if path == "" {
			const defaultPath = "configs/shipguard.yaml"

			_, err := os.Stat(defaultPath)
			switch {
			case err == nil:
				path = defaultPath
			case !os.IsNotExist(err):
				return config.Resolved{}, err
			}
		}
	} else if path == "" {
		return config.Resolved{}, fmt.Errorf(
			"--config must not be empty",
		)
	}

	overrides := config.Settings{}

	fields := map[string]struct {
		value  string
		target *string
	}{
		"log-level":  {o.LogLevel, &overrides.LogLevel},
		"log-format": {o.LogFormat, &overrides.LogFormat},
		"namespace":  {o.Namespace, &overrides.Namespace},
		"output":     {o.Output, &overrides.Output},
		"timeout":    {o.Timeout, &overrides.Timeout},
	}

	for name, field := range fields {
		if cmd.Flags().Changed(name) {
			if field.value == "" {
				return config.Resolved{}, fmt.Errorf(
					"--%s must not be empty", name,
				)
			}
			*field.target = field.value
		}
	}

	if cmd.Flags().Changed("env") && o.Environment == "" {
		return config.Resolved{}, fmt.Errorf(
			"--env must not be empty",
		)
	}

	return config.Resolve(config.Options{
		Path:        path,
		Environment: o.Environment,
		Overrides:   overrides,
	})
}

func Execute(
	ctx context.Context,
	args []string,
	out, errOut io.Writer,
) int {
	root := NewRoot(out, errOut)
	root.SetArgs(args)

	err := root.ExecuteContext(ctx)
	if err == nil {
		return 0
	}

	var exitErr *ExitError

	if errors.As(err, &exitErr) {
		return exitErr.Code
	}

	fmt.Fprintln(errOut, "error:", err)
	return 2
}
