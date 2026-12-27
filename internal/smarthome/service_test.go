package smarthome

import (
	"context"
	"testing"
	"time"

	"github.com/kaweue/shc-mcp/internal/shc"
)

// fakeController keeps switch states in memory.
type fakeController struct {
	devices  []shc.Device
	states   map[string]shc.SwitchState
	readErr  map[string]error
	writeErr error
	// ignoreReads is how many reads still return the old state after a write.
	ignoreReads int

	pending map[string]shc.SwitchState
	writes  int
}

func (f *fakeController) Devices(context.Context) ([]shc.Device, error) { return f.devices, nil }

func (f *fakeController) Rooms(context.Context) ([]shc.Room, error) {
	return []shc.Room{{ID: "r1", Name: "Kitchen"}, {ID: "r2", Name: "Office"}}, nil
}

func (f *fakeController) PowerSwitch(_ context.Context, id string) (shc.SwitchState, error) {
	if err := f.readErr[id]; err != nil {
		return "", err
	}
	if want, ok := f.pending[id]; ok {
		if f.ignoreReads == 0 {
			f.states[id] = want
		} else {
			f.ignoreReads--
		}
	}
	return f.states[id], nil
}

func (f *fakeController) SetPowerSwitch(_ context.Context, id string, state shc.SwitchState) error {
	f.writes++
	if f.writeErr != nil {
		return f.writeErr
	}
	f.pending[id] = state
	return nil
}

func newFake() *fakeController {
	power := []string{shc.ServicePowerSwitch}
	return &fakeController{
		devices: []shc.Device{
			{ID: "p1", Name: "Lamp", Model: "PSM", RoomID: "r1", Status: "AVAILABLE", ServiceIDs: power},
			{ID: "p2", Name: "Fan", Model: "PLUG_COMPACT", RoomID: "r1", ServiceIDs: power},
			{ID: "p3", Name: "Fan", Model: "PLUG_COMPACT", RoomID: "r2", ServiceIDs: power},
			{ID: "l1", Name: "Ceiling light", Model: "BSM", RoomID: "r1", ServiceIDs: power},
			{ID: "l2#3", Name: "LED", Model: "MICROMODULE_LIGHT_ATTACHED", RoomID: "r2", ServiceIDs: power},
			{ID: "l3", Name: "Dimmer", Model: "MICROMODULE_DIMMER", RoomID: "r2", ServiceIDs: append(power, "MultiLevelSwitch")},
			{ID: "x1", Name: "Relay", Model: "MICROMODULE_RELAY", RoomID: "r2", ServiceIDs: power},
			{ID: "x2", Name: "Light module", Model: "MICROMODULE_LIGHT_CONTROL"},
			{ID: "t1", Name: "Thermostat", Model: "TRV", RoomID: "r1"},
		},
		states:  map[string]shc.SwitchState{"p1": shc.Off, "p2": shc.On, "p3": shc.Off, "l1": shc.Off, "l2#3": shc.Off, "l3": shc.On, "x1": shc.Off},
		pending: map[string]shc.SwitchState{},
	}
}

func newTestService(c Controller) *Service {
	s := NewService(c)
	s.confirmTimeout, s.confirmInterval = 50*time.Millisecond, time.Millisecond
	return s
}

func TestDevicesListsEverythingWithRoom(t *testing.T) {
	devices, err := newTestService(newFake()).Devices(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 9 || devices[8].Name != "Thermostat" || devices[8].Room != "Kitchen" {
		t.Errorf("got %+v", devices)
	}
}
