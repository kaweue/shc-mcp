package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/kaweue/shc-mcp/internal/smarthome"
)

type setLightInput struct {
	Light string `json:"light" jsonschema:"name (case-insensitive) or ID of the light"`
	On    bool   `json:"on" jsonschema:"true to turn the light on, false to turn it off"`
}

func registerSetLight(server *mcp.Server, service Service) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "set_light",
		Description: "Turn one light on or off.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false), IdempotentHint: true, OpenWorldHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in setLightInput) (*mcp.CallToolResult, smarthome.Switchable, error) {
		light, err := service.SetLight(ctx, in.Light, in.On)
		return nil, light, err
	})
}
