package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"example.com/devflow/internal/devdoctor/backend"
	"example.com/devflow/internal/devdoctor/protocol"
	"github.com/spf13/cobra"
)

type ExitError struct {
	Code int
}

func (e *ExitError) Error() string {
	return fmt.Sprintf(
		"diagnostic execution incomplete: %d",
		e.Code,
	)
}

func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "devdoctor",
		Short:         "Evidence-based developer diagnostics",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.AddCommand(newDiagnoseCommand())

	return root
}

func newDiagnoseCommand() *cobra.Command {
	var contextName string
	var namespace string
	var workload string
	var fixturePath string

	cmd := &cobra.Command{
		Use:   "diagnose",
		Short: "Inspect a recorded diagnostic response",
		Args:  cobra.NoArgs,

		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			kind, name, ok := strings.Cut(
				workload,
				"/",
			)

			if !ok || strings.Contains(name, "/") {
				return fmt.Errorf(
					"workload must use kind/name",
				)
			}

			request := protocol.Request{
				Version: protocol.Version,
				Target: protocol.Target{
					Context:   contextName,
					Namespace: namespace,
					Kind:      kind,
					Name:      name,
				},
			}

			if err := request.Validate(); err != nil {
				return err
			}

			source := backend.Fixture{
				Path: fixturePath,
			}

			response, err := source.Diagnose(
				cmd.Context(),
				request,
			)

			if err != nil {
				return err
			}

			encoder := json.NewEncoder(
				cmd.OutOrStdout(),
			)

			encoder.SetIndent("", "  ")

			if err := encoder.Encode(response); err != nil {
				return err
			}

			if code := response.ExitCode(); code != 0 {
				return &ExitError{Code: code}
			}

			return nil
		},
	}

	cmd.Flags().StringVar(
		&contextName,
		"context",
		"",
		"Recorded Kubernetes context",
	)

	cmd.Flags().StringVar(
		&namespace,
		"namespace",
		"",
		"Workload namespace",
	)

	cmd.Flags().StringVar(
		&workload,
		"workload",
		"",
		"Workload in kind/name format",
	)

	cmd.Flags().StringVar(
		&fixturePath,
		"fixture",
		"",
		"Offline diagnostic response fixture",
	)

	for _, name := range []string{
		"context",
		"namespace",
		"workload",
		"fixture",
	} {
		if err := cmd.MarkFlagRequired(name); err != nil {
			panic(err)
		}
	}

	return cmd
}
