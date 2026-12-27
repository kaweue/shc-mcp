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
	ErrNotFound     = errors.New("not found")
	ErrAmbiguous    = errors.New("several have this name, use the ID")
	ErrNotConfirmed = errors.New("device did not confirm the change")
)

// StateUnknown is the state of a device that could not be read.
const StateUnknown = "UNKNOWN"

// Switchable is a device that can be turned on and off.
type Switchable struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Room   string `json:"room,omitempty"`
	Status string `json:"status" jsonschema:"availability, for example AVAILABLE"`
	State  string `json:"state" jsonschema:"ON, OFF or UNKNOWN"`
}

// kind is a group of switchable devices that users address separately. Devices
// are recognised by model, because many different ones have a power switch.
type kind struct {
	name    string // for error messages
	isModel func(model string) bool
}

func (k kind) matches(d shc.Device) bool {
	return slices.Contains(d.ServiceIDs, shc.ServicePowerSwitch) && k.isModel(d.Model)
}

// list returns the devices of a kind with their current state.
func (s *Service) list(ctx context.Context, k kind) ([]Switchable, error) {
	found, err := s.find(ctx, k)
	if err != nil {
		return nil, err
	}
	for i := range found {
		// One device that cannot be read must not hide the others.
		if state, err := s.controller.PowerSwitch(ctx, found[i].ID); err == nil && state != "" {
			found[i].State = string(state)
		}
	}
	return found, ctx.Err()
}

// set switches the device of a kind with the given ID or name, ignoring case,
// and waits until the controller reports the new state.
func (s *Service) set(ctx context.Context, k kind, ref string, on bool) (Switchable, error) {
	candidates, err := s.find(ctx, k)
	if err != nil {
		return Switchable{}, err
	}
	device, err := pick(candidates, k, ref)
	if err != nil {
		return Switchable{}, err
	}
	want := shc.Off
	if on {
		want = shc.On
	}
	if err := s.controller.SetPowerSwitch(ctx, device.ID, want); err != nil {
		return Switchable{}, fmt.Errorf("switching %q %s: %w", device.Name, want, err)
	}
	if err := s.confirm(ctx, device.ID, want); err != nil {
		return Switchable{}, fmt.Errorf("switching %q %s: %w", device.Name, want, err)
	}
	device.State = string(want)
	return device, nil
}

// find returns the devices of a kind without reading their state.
func (s *Service) find(ctx context.Context, k kind) ([]Switchable, error) {
	devices, err := s.controller.Devices(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing devices: %w", err)
	}
	rooms, err := s.roomNames(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing rooms: %w", err)
	}
	found := []Switchable{}
	for _, d := range devices {
		if k.matches(d) {
			found = append(found, Switchable{ID: d.ID, Name: d.Name, Room: rooms[d.RoomID], Status: d.Status, State: StateUnknown})
		}
	}
	return found, nil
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

func pick(candidates []Switchable, k kind, ref string) (Switchable, error) {
	ref = strings.TrimSpace(ref)
	var matches []Switchable
	for _, c := range candidates {
		if c.ID == ref {
			return c, nil
		}
		if strings.EqualFold(c.Name, ref) {
			matches = append(matches, c)
		}
	}
	switch len(matches) {
	case 0:
		return Switchable{}, fmt.Errorf("%s %q %w (available: %s)", k.name, ref, ErrNotFound, describe(candidates))
	case 1:
		return matches[0], nil
	default:
		return Switchable{}, fmt.Errorf("%s %q: %w: %s", k.name, ref, ErrAmbiguous, describe(matches))
	}
}

func describe(devices []Switchable) string {
	if len(devices) == 0 {
		return "none"
	}
	parts := make([]string, len(devices))
	for i, d := range devices {
		parts[i] = fmt.Sprintf("%q in %q with ID %s", d.Name, d.Room, d.ID)
	}
	return strings.Join(parts, ", ")
}
