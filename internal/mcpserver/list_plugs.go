package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/kaweue/shc-mcp/internal/smarthome"
)

type listPlugsOutput struct {
	Plugs []smarthome.Switchable `json:"plugs"`
}

func registerListPlugs(server *mcp.Server, service Service) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_smart_plugs",
		Description: "List the smart plugs in the home with their room, availability and on/off state.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, listPlugsOutput, error) {
		plugs, err := service.Plugs(ctx)
		return nil, listPlugsOutput{Plugs: plugs}, err
	})
}
