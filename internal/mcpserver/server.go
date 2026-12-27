// Package mcpserver exposes the smart home service as MCP tools.
//
// Each tool lives in its own file. To add one, write its register function
// and call it in New.
package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/kaweue/shc-mcp/internal/smarthome"
)

// instructions are sent to the model when it connects. They only guide it;
// limits that must hold belong in the smarthome package.
const instructions = `Controls lights and smart plugs in the user's home. Switching a plug cuts or restores power to a real appliance.

- Switch something only when the user asks for it.
- If the user's words do not clearly match one light or plug, list them and ask which one they mean. Do not guess.
- A lamp may be connected to a smart plug. If no light matches, look at the plugs too.
- Confirm before switching a plug whose name suggests that an unexpected change could cause harm, such as a heater, fridge, freezer, medical device, alarm or server.
- A device that is not AVAILABLE may not respond. Report failures instead of retrying repeatedly.`

// Service is what the tools need. *smarthome.Service implements it.
type Service interface {
	Plugs(ctx context.Context) ([]smarthome.Switchable, error)
	SetPlug(ctx context.Context, ref string, on bool) (smarthome.Switchable, error)
	Lights(ctx context.Context) ([]smarthome.Switchable, error)
	SetLight(ctx context.Context, ref string, on bool) (smarthome.Switchable, error)
}

// New returns an MCP server with all tools. The caller chooses the transport.
func New(service Service, version string) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "shc-mcp", Version: version}, &mcp.ServerOptions{Instructions: instructions})
	registerListPlugs(server, service)
	registerSetPlug(server, service)
	registerListLights(server, service)
	registerSetLight(server, service)
	return server
}
