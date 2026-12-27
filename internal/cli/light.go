package cli

import "github.com/spf13/cobra"

func newLightCommand(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "light",
		Short: "List and switch lights",
	}
	cmd.AddCommand(
		newLightListCommand(a),
		newLightSwitchCommand(a, "on", true),
		newLightSwitchCommand(a, "off", false),
	)
	return cmd
}
