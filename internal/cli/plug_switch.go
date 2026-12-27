package cli

import "github.com/spf13/cobra"

// newPlugSwitchCommand returns the "on" or the "off" command.
func newPlugSwitchCommand(a *app, name string, on bool) *cobra.Command {
	return &cobra.Command{
		Use:   name + " NAME_OR_ID",
		Short: "Turn a smart plug " + name,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			service, err := a.service()
			if err != nil {
				return err
			}
			plug, err := service.SetPlug(cmd.Context(), args[0], on)
			if err != nil {
				return err
			}
			return printSwitchables(cmd.OutOrStdout(), plug)
		},
	}
}
