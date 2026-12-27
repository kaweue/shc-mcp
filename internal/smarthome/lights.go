package smarthome

import "context"

var lights = kind{
	name: "light",
	isModel: func(model string) bool {
		switch model {
		case "BSM", // first-generation light switch
			"MICROMODULE_LIGHT_ATTACHED", // one output of a light module
			"MICROMODULE_DIMMER":
			return true
		}
		return false
	},
}

// Lights lists the lights with their current state.
func (s *Service) Lights(ctx context.Context) ([]Switchable, error) {
	return s.list(ctx, lights)
}

// SetLight switches the light with the given ID or name, ignoring case, and
// waits until the controller reports the new state.
func (s *Service) SetLight(ctx context.Context, ref string, on bool) (Switchable, error) {
	return s.set(ctx, lights, ref, on)
}
