package cli

import (
	"context"
	"errors"
	"testing"

	"github.com/kaweue/shc-mcp/internal/config"
)

func TestPreparePairing(t *testing.T) {
	dir := config.Dir(t.TempDir())
	identify := func(_ context.Context, host string) (string, error) { return "controller at " + host, nil }

	if _, err := preparePairing(t.Context(), dir, "", identify); !errors.Is(err, config.ErrNotConfigured) {
		t.Errorf("without a host: got error %v, want ErrNotConfigured", err)
	}

	if _, err := preparePairing(t.Context(), dir, "192.0.2.1", identify); err != nil {
		t.Fatal(err)
	}
	first, err := dir.Load()
	if err != nil {
		t.Fatal(err)
	}
	if first.Host != "192.0.2.1" || first.ControllerID != "controller at 192.0.2.1" || first.ClientID == "" {
		t.Errorf("got %+v", first)
	}

	// Pairing again, even at a new address, must not register a second client.
	if _, err := preparePairing(t.Context(), dir, "192.0.2.2", identify); err != nil {
		t.Fatal(err)
	}
	second, err := dir.Load()
	if err != nil {
		t.Fatal(err)
	}
	if second.Host != "192.0.2.2" || second.ClientID != first.ClientID {
		t.Errorf("got %+v after %+v", second, first)
	}
}
