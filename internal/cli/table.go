package cli

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/kaweue/shc-mcp/internal/smarthome"
)

func printTable(w io.Writer, header []string, rows [][]string) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, strings.Join(header, "\t"))
	for _, row := range rows {
		fmt.Fprintln(tw, strings.Join(row, "\t"))
	}
	return tw.Flush()
}

func printSwitchables(w io.Writer, devices ...smarthome.Switchable) error {
	rows := make([][]string, len(devices))
	for i, d := range devices {
		rows[i] = []string{d.Name, d.Room, d.State, d.Status, d.ID}
	}
	return printTable(w, []string{"NAME", "ROOM", "STATE", "STATUS", "ID"}, rows)
}
