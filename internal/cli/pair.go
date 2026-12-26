package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/kaweue/shc-mcp/internal/config"
	"github.com/kaweue/shc-mcp/internal/shc"
)

func newPairCommand(a *app) *cobra.Command {
	var host string
	cmd := &cobra.Command{
		Use:   "pair",
		Short: "Register this computer with the controller",
		Long: `Register this computer with the controller.

You need the system password that was set when the controller was installed, and
access to the button on the front of the controller. --host is needed the first
time, and again if the controller's address changes.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			dir, err := a.dir()
			if err != nil {
				return err
			}
			client, err := preparePairing(cmd.Context(), dir, host)
			if err != nil {
				return err
			}
			password, err := askPassword(cmd)
			if err != nil {
				return err
			}
			cmd.PrintErr("Press the controller's button until its LEDs flash, then press Enter here. ")
			if _, err := bufio.NewReader(os.Stdin).ReadString('\n'); err != nil {
				return fmt.Errorf("waiting for Enter: %w", err)
			}
			if err := client.Register(cmd.Context(), password); err != nil {
				return fmt.Errorf("pairing failed (a TLS certificate error usually means that the LEDs were not flashing): %w", err)
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Paired.")
			return nil
		},
	}
	cmd.Flags().StringVar(&host, "host", "", "IP address or host name of the controller")
	return cmd
}

// preparePairing stores the controller's address, if host is set, and creates the client certificate if needed.
func preparePairing(ctx context.Context, dir config.Dir, host string) (*shc.Client, error) {
	var cfg config.Config
	var err error
	if host == "" {
		cfg, err = dir.Load()
	} else {
		cfg.Host = host
		if cfg.ControllerID, err = shc.Identify(ctx, host); err == nil {
			err = dir.Save(cfg)
		}
	}
	if err != nil {
		return nil, err
	}
	cert, err := dir.EnsureCertificate(shc.GenerateCertificate)
	if err != nil {
		return nil, err
	}
	return shc.New(shc.Config{Host: cfg.Host, ControllerID: cfg.ControllerID, Certificate: cert})
}

func askPassword(cmd *cobra.Command) (string, error) {
	cmd.PrintErr("System password (not shown): ")
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	cmd.PrintErrln()
	if err != nil {
		return "", fmt.Errorf("reading password, which needs a terminal: %w", err)
	}
	if len(password) == 0 {
		return "", errors.New("the password is empty")
	}
	return string(password), nil
}
