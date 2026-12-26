package cli

import (
	"io"

	"github.com/spf13/cobra"

	"github.com/kaweue/shc-mcp/internal/smarthome"
)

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

func printPlugs(w io.Writer, plugs ...smarthome.Plug) error {
	rows := make([][]string, len(plugs))
	for i, p := range plugs {
		rows[i] = []string{p.Name, p.Room, p.State, p.Status, p.ID}
	}
	return printTable(w, []string{"NAME", "ROOM", "STATE", "STATUS", "ID"}, rows)
}
