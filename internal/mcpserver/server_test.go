package mcpserver

import (
	"context"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/kaweue/shc-mcp/internal/smarthome"
)

type fakeService struct {
	ref string
	on  bool

	light   string
	lightOn bool
}

func (f *fakeService) Plugs(context.Context) ([]smarthome.Switchable, error) {
	return []smarthome.Switchable{{ID: "p1", Name: "Lamp", State: "OFF"}}, nil
}

func (f *fakeService) SetPlug(_ context.Context, ref string, on bool) (smarthome.Switchable, error) {
	if ref == "missing" {
		return smarthome.Switchable{}, smarthome.ErrNotFound
	}
	f.ref, f.on = ref, on
	return smarthome.Switchable{ID: "p1", Name: "Lamp", State: "ON"}, nil
}

func (f *fakeService) Lights(context.Context) ([]smarthome.Switchable, error) {
	return []smarthome.Switchable{{ID: "l1", Name: "LED", State: "OFF"}}, nil
}

func (f *fakeService) SetLight(_ context.Context, ref string, on bool) (smarthome.Switchable, error) {
	f.light, f.lightOn = ref, on
	return smarthome.Switchable{ID: "l1", Name: "LED", State: "ON"}, nil
}

func TestTools(t *testing.T) {
	service := &fakeService{}
	serverSide, clientSide := mcp.NewInMemoryTransports()
	if _, err := New(service, "test").Connect(t.Context(), serverSide, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(t.Context(), clientSide, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	if session.InitializeResult().Instructions != instructions {
		t.Error("the instructions were not sent")
	}
	call := func(name string, args map[string]any) (text string, isError bool) {
		t.Helper()
		result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			t.Fatal(err)
		}
		return result.Content[0].(*mcp.TextContent).Text, result.IsError
	}

	if text, isError := call("list_smart_plugs", map[string]any{}); isError || !strings.Contains(text, `"Lamp"`) {
		t.Errorf("list_smart_plugs: %s", text)
	}
	if text, isError := call("set_smart_plug", map[string]any{"plug": "Lamp", "on": true}); isError || service.ref != "Lamp" || !service.on {
		t.Errorf("set_smart_plug: %s, service got %+v", text, service)
	}
	if text, isError := call("list_lights", map[string]any{}); isError || !strings.Contains(text, `"LED"`) {
		t.Errorf("list_lights: %s", text)
	}
	if text, isError := call("set_light", map[string]any{"light": "LED", "on": true}); isError || service.light != "LED" || !service.lightOn {
		t.Errorf("set_light: %s, service got %+v", text, service)
	}
	if text, isError := call("set_smart_plug", map[string]any{"plug": "missing", "on": true}); !isError || !strings.Contains(text, "not found") {
		t.Errorf("a failure must reach the model as a tool error, got: %s", text)
	}
}
