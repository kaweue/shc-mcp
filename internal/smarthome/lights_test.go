package smarthome

import (
	"errors"
	"testing"

	"github.com/kaweue/shc-mcp/internal/shc"
)

func TestLightsListsOnlyLights(t *testing.T) {
	lights, err := newTestService(newFake()).Lights(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	want := []Switchable{
		{ID: "l1", Name: "Ceiling light", Room: "Kitchen", State: "OFF"},
		{ID: "l2#3", Name: "LED", Room: "Office", State: "OFF"},
		{ID: "l3", Name: "Dimmer", Room: "Office", State: "ON"},
	}
	if len(lights) != len(want) {
		t.Fatalf("got %+v, want %+v", lights, want)
	}
	for i := range want {
		if lights[i] != want[i] {
			t.Errorf("got %+v, want %+v", lights[i], want[i])
		}
	}
}

func TestSetLight(t *testing.T) {
	fake := newFake()
	light, err := newTestService(fake).SetLight(t.Context(), "led", true)
	if err != nil {
		t.Fatal(err)
	}
	if light.ID != "l2#3" || light.State != "ON" || fake.states["l2#3"] != shc.On {
		t.Errorf("got %+v, controller has %s", light, fake.states["l2#3"])
	}
}

func TestSetLightRefusesOtherDevices(t *testing.T) {
	for _, ref := range []string{"Lamp", "p1", "Relay", "Light module"} {
		fake := newFake()
		if _, err := newTestService(fake).SetLight(t.Context(), ref, true); !errors.Is(err, ErrNotFound) {
			t.Errorf("%s: got error %v, want ErrNotFound", ref, err)
		}
		if fake.writes != 0 {
			t.Errorf("%s: a device was switched", ref)
		}
	}
}
