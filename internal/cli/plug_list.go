package cli

import "github.com/spf13/cobra"

func newPlugListCommand(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List smart plugs and their state",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			service, err := a.service()
			if err != nil {
				return err
			}
			plugs, err := service.Plugs(cmd.Context())
			if err != nil {
				return err
			}
			return printSwitchables(cmd.OutOrStdout(), plugs...)
		},
	}
}
