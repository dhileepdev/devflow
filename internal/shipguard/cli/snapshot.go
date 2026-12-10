package cli

import (
	"context"
	"fmt"
	"time"

	"example.com/devflow/internal/platform/kube"
	"example.com/devflow/internal/shipguard/cluster"

	"github.com/spf13/cobra"
)

func newSnapshotCommand() *cobra.Command {
	var opts kube.Options
	var totalTimeout time.Duration

	cmd := &cobra.Command{
		Use:   "snapshot",
		Short: "Collect namespace resource constraints",
		Args:  cobra.NoArgs,

		RunE: func(cmd *cobra.Command, args []string) error {
			if totalTimeout <= 0 {
				return fmt.Errorf(
					"collection timeout must be positive",
				)
			}

			if err := opts.Validate(); err != nil {
				return err
			}

			ctx, cancel := context.WithTimeout(
				cmd.Context(),
				totalTimeout,
			)
			defer cancel()

			client, err := kube.NewClient(opts)
			if err != nil {
				return err
			}

			collector := cluster.Collector{
				Client: client,
			}

			snapshot, err := collector.Collect(
				ctx,
				opts.Context,
				opts.Namespace,
			)

			if err != nil {
				return err
			}

			return cluster.WriteSnapshot(
				cmd.OutOrStdout(),
				snapshot,
			)
		},
	}

	cmd.Flags().StringVar(
		&opts.Kubeconfig,
		"kubeconfig",
		"",
		"Path to kubeconfig",
	)

	cmd.Flags().StringVar(
		&opts.Context,
		"context",
		"",
		"Explicit Kubernetes context",
	)

	cmd.Flags().StringVar(
		&opts.Namespace,
		"namespace",
		"",
		"Target namespace",
	)

	cmd.Flags().DurationVar(
		&opts.Timeout,
		"request-timeout",
		10*time.Second,
		"Timeout for individual API requests",
	)

	cmd.Flags().DurationVar(
		&totalTimeout,
		"collection-timeout",
		30*time.Second,
		"Overall collection timeout",
	)

	return cmd
}
