package smarthome

import (
	"context"
	"errors"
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
			{ID: "t1", Name: "Thermostat", Model: "TRV", RoomID: "r1"},
		},
		states:  map[string]shc.SwitchState{"p1": shc.Off, "p2": shc.On, "p3": shc.Off, "l1": shc.Off},
		pending: map[string]shc.SwitchState{},
	}
}

func newTestService(c Controller) *Service {
	s := NewService(c)
	s.confirmTimeout, s.confirmInterval = 50*time.Millisecond, time.Millisecond
	return s
}

func TestPlugsListsOnlyPlugs(t *testing.T) {
	plugs, err := newTestService(newFake()).Plugs(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(plugs) != 3 {
		t.Fatalf("got %d plugs, want 3: %+v", len(plugs), plugs)
	}
	want := Plug{ID: "p1", Name: "Lamp", Room: "Kitchen", Status: "AVAILABLE", State: "OFF"}
	if plugs[0] != want {
		t.Errorf("got %+v, want %+v", plugs[0], want)
	}
}

func TestPlugsKeepsUnreadablePlug(t *testing.T) {
	fake := newFake()
	fake.readErr = map[string]error{"p1": errors.New("unreachable")}
	plugs, err := newTestService(fake).Plugs(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if plugs[0].State != StateUnknown || plugs[1].State != "ON" {
		t.Errorf("got states %s and %s, want UNKNOWN and ON", plugs[0].State, plugs[1].State)
	}
}

func TestSetPlug(t *testing.T) {
	tests := []struct {
		name, ref string
		on        bool
		wantID    string
		wantState shc.SwitchState
	}{
		{"by name", "Lamp", true, "p1", shc.On},
		{"by name, ignoring case and spaces", " lamp ", true, "p1", shc.On},
		{"by ID", "p2", false, "p2", shc.Off},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()
			fake.ignoreReads = 2 // the plug switches with a delay
			plug, err := newTestService(fake).SetPlug(t.Context(), tt.ref, tt.on)
			if err != nil {
				t.Fatal(err)
			}
			if plug.ID != tt.wantID || plug.State != string(tt.wantState) || fake.states[tt.wantID] != tt.wantState {
				t.Errorf("got %+v, controller has %s", plug, fake.states[tt.wantID])
			}
		})
	}
}

func TestSetPlugRefusesWithoutSwitching(t *testing.T) {
	tests := []struct {
		name, ref string
		want      error
	}{
		{"unknown name", "Toaster", ErrPlugNotFound},
		{"ambiguous name", "Fan", ErrPlugAmbiguous},
		{"device that is not a plug", "Ceiling light", ErrPlugNotFound},
		{"ID of a device that is not a plug", "l1", ErrPlugNotFound},
		{"empty", "", ErrPlugNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()
			if _, err := newTestService(fake).SetPlug(t.Context(), tt.ref, true); !errors.Is(err, tt.want) {
				t.Errorf("got error %v, want %v", err, tt.want)
			}
			if fake.writes != 0 {
				t.Error("a device was switched")
			}
		})
	}
}

func TestSetPlugReportsFailure(t *testing.T) {
	t.Run("rejected by the controller", func(t *testing.T) {
		fake := newFake()
		fake.writeErr = errors.New("rejected")
		if _, err := newTestService(fake).SetPlug(t.Context(), "p1", true); !errors.Is(err, fake.writeErr) {
			t.Errorf("got error %v", err)
		}
	})
	t.Run("never confirmed", func(t *testing.T) {
		fake := newFake()
		fake.ignoreReads = 1 << 30
		if _, err := newTestService(fake).SetPlug(t.Context(), "p1", true); !errors.Is(err, ErrNotConfirmed) {
			t.Errorf("got error %v, want ErrNotConfirmed", err)
		}
	})
}

func TestDevicesListsEverythingWithRoom(t *testing.T) {
	devices, err := newTestService(newFake()).Devices(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 5 || devices[4].Name != "Thermostat" || devices[4].Room != "Kitchen" {
		t.Errorf("got %+v", devices)
	}
}
