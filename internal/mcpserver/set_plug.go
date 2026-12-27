package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/kaweue/shc-mcp/internal/smarthome"
)

type setPlugInput struct {
	Plug string `json:"plug" jsonschema:"name (case-insensitive) or ID of the smart plug"`
	On   bool   `json:"on" jsonschema:"true to turn the plug on, false to turn it off"`
}

func registerSetPlug(server *mcp.Server, service Service) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "set_smart_plug",
		Description: "Turn one smart plug on or off. This restores or cuts power to whatever is plugged in.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true), IdempotentHint: true, OpenWorldHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in setPlugInput) (*mcp.CallToolResult, smarthome.Switchable, error) {
		plug, err := service.SetPlug(ctx, in.Plug, in.On)
		return nil, plug, err
	})
}
