package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/kaweue/shc-mcp/internal/smarthome"
)

type listLightsOutput struct {
	Lights []smarthome.Switchable `json:"lights"`
}

func registerListLights(server *mcp.Server, service Service) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_lights",
		Description: "List the lights in the home with their room, availability and on/off state.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, listLightsOutput, error) {
		lights, err := service.Lights(ctx)
		return nil, listLightsOutput{Lights: lights}, err
	})
}
