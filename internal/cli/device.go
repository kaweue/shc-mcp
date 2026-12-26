package cli

import "github.com/spf13/cobra"

func newDeviceCommand(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "device",
		Short: "Inspect devices of any kind",
	}
	cmd.AddCommand(newDeviceListCommand(a))
	return cmd
}
