package cli

import (
	"github.com/spf13/cobra"
)

func newDeviceListCommand(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all devices",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			service, err := a.service()
			if err != nil {
				return err
			}
			devices, err := service.Devices(cmd.Context())
			if err != nil {
				return err
			}
			rows := make([][]string, len(devices))
			for i, d := range devices {
				rows[i] = []string{d.Name, d.Room, d.Model, d.Status, d.ID}
			}
			return printTable(cmd.OutOrStdout(), []string{"NAME", "ROOM", "MODEL", "STATUS", "ID"}, rows)
		},
	}
}
