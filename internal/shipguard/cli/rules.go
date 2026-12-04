package cli

import (
	"encoding/json"
	"fmt"

	"example.com/devflow/internal/shipguard/engine"

	"github.com/spf13/cobra"
)

func newRulesCommand() *cobra.Command {
	parent := &cobra.Command{
		Use:   "rules",
		Short: "Discover validation rules",
	}

	list := &cobra.Command{
		Use:   "list",
		Short: "List registered validation rules",
		Args:  cobra.NoArgs,

		RunE: func(cmd *cobra.Command, args []string) error {
			registry, err := engine.DefaultRegistry()
			if err != nil {
				return err
			}

			encoder := json.NewEncoder(
				cmd.OutOrStdout(),
			)

			encoder.SetIndent("", "  ")

			return encoder.Encode(
				registry.Metadata(),
			)
		},
	}

	describe := &cobra.Command{
		Use:   "describe RULE_ID",
		Short: "Describe a validation rule",
		Args:  cobra.ExactArgs(1),

		RunE: func(cmd *cobra.Command, args []string) error {
			registry, err := engine.DefaultRegistry()
			if err != nil {
				return err
			}

			rule, exists := registry.Get(args[0])

			if !exists {
				return fmt.Errorf(
					"unknown rule: %s",
					args[0],
				)
			}

			encoder := json.NewEncoder(
				cmd.OutOrStdout(),
			)

			encoder.SetIndent("", "  ")

			return encoder.Encode(
				rule.Metadata(),
			)
		},
	}

	parent.AddCommand(list, describe)

	return parent
}
