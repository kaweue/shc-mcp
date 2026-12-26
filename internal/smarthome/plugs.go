package smarthome

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/kaweue/shc-mcp/internal/shc"
)

// Errors callers can check for with errors.Is.
var (
	ErrPlugNotFound  = errors.New("smart plug not found")
	ErrPlugAmbiguous = errors.New("several smart plugs have this name, use the ID")
	ErrNotConfirmed  = errors.New("smart plug did not confirm the change")
)

// StateUnknown is the state of a plug that could not be read.
const StateUnknown = "UNKNOWN"

// Plug is a smart plug.
type Plug struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Room   string `json:"room,omitempty"`
	Status string `json:"status" jsonschema:"availability, for example AVAILABLE"`
	State  string `json:"state" jsonschema:"ON, OFF or UNKNOWN"`
}

// Plugs lists the smart plugs with their current state.
func (s *Service) Plugs(ctx context.Context) ([]Plug, error) {
	plugs, err := s.plugs(ctx)
	if err != nil {
		return nil, err
	}
	for i := range plugs {
		// One plug that cannot be read must not hide the others.
		if state, err := s.controller.PowerSwitch(ctx, plugs[i].ID); err == nil && state != "" {
			plugs[i].State = string(state)
		}
	}
	return plugs, ctx.Err()
}

// SetPlug switches the plug with the given ID or name, ignoring case, and
// waits until the controller reports the new state.
func (s *Service) SetPlug(ctx context.Context, ref string, on bool) (Plug, error) {
	plugs, err := s.plugs(ctx)
	if err != nil {
		return Plug{}, err
	}
	plug, err := findPlug(plugs, ref)
	if err != nil {
		return Plug{}, err
	}
	want := shc.Off
	if on {
		want = shc.On
	}
	if err := s.controller.SetPowerSwitch(ctx, plug.ID, want); err != nil {
		return Plug{}, fmt.Errorf("switching %q %s: %w", plug.Name, want, err)
	}
	if err := s.confirm(ctx, plug.ID, want); err != nil {
		return Plug{}, fmt.Errorf("switching %q %s: %w", plug.Name, want, err)
	}
	plug.State = string(want)
	return plug, nil
}

// plugs lists the smart plugs without reading their state.
func (s *Service) plugs(ctx context.Context) ([]Plug, error) {
	devices, err := s.controller.Devices(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing devices: %w", err)
	}
	rooms, err := s.roomNames(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing rooms: %w", err)
	}
	plugs := []Plug{}
	for _, d := range devices {
		if isPlug(d) {
			plugs = append(plugs, Plug{ID: d.ID, Name: d.Name, Room: rooms[d.RoomID], Status: d.Status, State: StateUnknown})
		}
	}
	return plugs, nil
}

// confirm waits until the controller reports the wanted state.
func (s *Service) confirm(ctx context.Context, id string, want shc.SwitchState) error {
	timeout := time.After(s.confirmTimeout)
	for {
		state, err := s.controller.PowerSwitch(ctx, id)
		if err == nil && state == want {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timeout:
			if err != nil {
				return fmt.Errorf("%w: %w", ErrNotConfirmed, err)
			}
			return fmt.Errorf("%w: it is still %s", ErrNotConfirmed, state)
		case <-time.After(s.confirmInterval):
		}
	}
}

// isPlug recognises plugs by model, because lights and relays have a power switch too.
func isPlug(d shc.Device) bool {
	return slices.Contains(d.ServiceIDs, shc.ServicePowerSwitch) &&
		(d.Model == "PSM" || strings.HasPrefix(d.Model, "PLUG_"))
}

func findPlug(plugs []Plug, ref string) (Plug, error) {
	ref = strings.TrimSpace(ref)
	var matches []Plug
	for _, p := range plugs {
		if p.ID == ref {
			return p, nil
		}
		if strings.EqualFold(p.Name, ref) {
			matches = append(matches, p)
		}
	}
	switch len(matches) {
	case 0:
		return Plug{}, fmt.Errorf("%w: %q (available: %s)", ErrPlugNotFound, ref, describe(plugs))
	case 1:
		return matches[0], nil
	default:
		return Plug{}, fmt.Errorf("%w: %s", ErrPlugAmbiguous, describe(matches))
	}
}

func describe(plugs []Plug) string {
	if len(plugs) == 0 {
		return "none"
	}
	parts := make([]string, len(plugs))
	for i, p := range plugs {
		parts[i] = fmt.Sprintf("%q in %q with ID %s", p.Name, p.Room, p.ID)
	}
	return strings.Join(parts, ", ")
}
