package cli

import "github.com/spf13/cobra"

func newPlugCommand(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "plug",
		Short: "List and switch smart plugs",
	}
	cmd.AddCommand(
		newPlugListCommand(a),
		newPlugSwitchCommand(a, "on", true),
		newPlugSwitchCommand(a, "off", false),
	)
	return cmd
}
