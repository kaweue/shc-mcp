package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"
	"unicode/utf8"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/kaweue/shc-mcp/internal/config"
	"github.com/kaweue/shc-mcp/internal/shc"
)

const (
	pairingTimeout  = 2 * time.Minute
	pairingInterval = 2 * time.Second
)

func newPairCommand(a *app) *cobra.Command {
	var host, password string
	cmd := &cobra.Command{
		Use:   "pair",
		Short: "Register this computer with the controller",
		Long: `Register this computer with the controller.

You need the system password that was set when the controller was installed, and
access to the button on the front of the controller. Press it briefly on a
Controller II. On the first generation, hold it until the LEDs flash. --host is needed the first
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
			if !cmd.Flags().Changed("password") {
				if password, err = askPassword(cmd); err != nil {
					return err
				}
			}
			if password == "" {
				return errors.New("the password is empty")
			}
			cmd.PrintErrln("Now press the controller's button. Controller II: one short press. First generation: hold until the LEDs flash.")
			cmd.PrintErrf("Waiting up to %s for pairing mode...\n", pairingTimeout)
			ctx, cancel := context.WithTimeout(cmd.Context(), pairingTimeout)
			defer cancel()
			err = client.RegisterWhenReady(ctx, password, pairingInterval)
			if errors.Is(err, shc.ErrWrongPassword) {
				// The length reveals typing, quoting and clipboard mistakes.
				return fmt.Errorf("pairing failed: %w; the password sent had %d characters, check that this is right and that it is not your Bosch account password",
					err, utf8.RuneCountInString(password))
			}
			if err != nil {
				return fmt.Errorf("pairing failed: %w", err)
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Paired.")
			return nil
		},
	}
	cmd.Flags().StringVar(&host, "host", "", "IP address or host name of the controller")
	cmd.Flags().StringVar(&password, "password", "", "system password; asked for if not set, which keeps it out of the shell history")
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
	return string(password), nil
}
