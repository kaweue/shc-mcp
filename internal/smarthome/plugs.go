package smarthome

import (
	"context"
	"strings"
)

var plugs = kind{
	name: "smart plug",
	isModel: func(model string) bool {
		return model == "PSM" || strings.HasPrefix(model, "PLUG_")
	},
}

// Plugs lists the smart plugs with their current state.
func (s *Service) Plugs(ctx context.Context) ([]Switchable, error) {
	return s.list(ctx, plugs)
}

// SetPlug switches the smart plug with the given ID or name, ignoring case,
// and waits until the controller reports the new state.
func (s *Service) SetPlug(ctx context.Context, ref string, on bool) (Switchable, error) {
	return s.set(ctx, plugs, ref, on)
}
