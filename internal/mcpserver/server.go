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

// Service is what the tools need. *smarthome.Service implements it.
type Service interface {
	Plugs(ctx context.Context) ([]smarthome.Plug, error)
	SetPlug(ctx context.Context, ref string, on bool) (smarthome.Plug, error)
}

// New returns an MCP server with all tools. The caller chooses the transport.
func New(service Service, version string) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "shc-mcp", Version: version}, nil)
	registerListPlugs(server, service)
	registerSetPlug(server, service)
	return server
}
