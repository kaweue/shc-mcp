// Package cli defines the command line interface.
//
// Each command lives in its own file. To add one, write a function that
// returns a *cobra.Command and add it in New, or to its parent command.
package cli

import (
	"runtime/debug"

	"github.com/spf13/cobra"

	"github.com/kaweue/shc-mcp/internal/config"
	"github.com/kaweue/shc-mcp/internal/shc"
	"github.com/kaweue/shc-mcp/internal/smarthome"
)

// app holds what the commands share.
type app struct {
	configDir string
}

// New returns the root command.
func New() *cobra.Command {
	a := &app{}
	root := &cobra.Command{
		Use:           "shc-mcp",
		Short:         "Control a Bosch Smart Home Controller over the local network",
		Version:       version(),
		SilenceUsage:  true,
		SilenceErrors: true, // main prints them
	}
	root.PersistentFlags().StringVar(&a.configDir, "config-dir", "", "configuration directory (default ~/.config/shc-mcp)")
	root.AddCommand(
		newPairCommand(a),
		newDeviceCommand(a),
		newPlugCommand(a),
		newLightCommand(a),
		newMCPCommand(a),
	)
	return root
}

func (a *app) dir() (config.Dir, error) {
	if a.configDir != "" {
		return config.Dir(a.configDir), nil
	}
	return config.DefaultDir()
}

// service connects the parts. Commands call it when they run, so that help
// works without any configuration.
func (a *app) service() (*smarthome.Service, error) {
	dir, err := a.dir()
	if err != nil {
		return nil, err
	}
	cfg, err := dir.Load()
	if err != nil {
		return nil, err
	}
	cert, err := dir.Certificate()
	if err != nil {
		return nil, err
	}
	client, err := shc.New(shc.Config{Host: cfg.Host, ControllerID: cfg.ControllerID, Certificate: cert})
	if err != nil {
		return nil, err
	}
	return smarthome.NewService(client), nil
}

func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "unknown"
}
