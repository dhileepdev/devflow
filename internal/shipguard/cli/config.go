package cli

import (
	"encoding/json"

	"github.com/spf13/cobra"
)

func newConfigCommand(opts *Options) *cobra.Command {
	parent := &cobra.Command{
		Use:   "config",
		Short: "Inspect ShipGuard configuration",
	}

	show := &cobra.Command{
		Use:   "show",
		Short: "Show resolved configuration",
		Args:  cobra.NoArgs,

		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := opts.Resolve(cmd)
			if err != nil {
				return err
			}

			encoder := json.NewEncoder(cmd.OutOrStdout())
			encoder.SetIndent("", "  ")

			return encoder.Encode(cfg)
		},
	}

	parent.AddCommand(show)

	return parent
}
