package cli

import "github.com/spf13/cobra"

func newLightListCommand(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List lights and their state",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			service, err := a.service()
			if err != nil {
				return err
			}
			lights, err := service.Lights(cmd.Context())
			if err != nil {
				return err
			}
			return printSwitchables(cmd.OutOrStdout(), lights...)
		},
	}
}
