// Package mcpserver assembles the MCP server and its HTTP bridge.
package mcpserver

import (
	"net/http"

	"github.com/go-core-fx/healthfx"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/tool"
)

const (
	implementationName        = "omnidesk-mcp"
	implementationTitle       = "OmniDesk MCP"
	implementationDescription = "OmniDesk support-desk MCP server - knowledge base + cases"
	implementationWebsiteURL  = "https://github.com/support-loop/omnidesk-mcp"
)

// Server is the MVP MCP server; tools arrive from the mcp_tools Fx group.
type Server struct {
	server *mcp.Server
}

// NewServer creates the MCP server served through the HTTP bridge. The
// implementation version comes from healthfx.Version supplied by the Fx graph;
// tools are the registered mcp_tools groups. metrics is optional: when present
// its middleware records every tools/call at a single server-owned point.
func NewServer(version healthfx.Version, tools []tool.Tool, metrics *tool.Metrics) *Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:        implementationName,
		Title:       implementationTitle,
		Description: implementationDescription,
		Version:     version.Version,
		WebsiteURL:  implementationWebsiteURL,
		Icons:       nil,
	}, nil)

	if metrics != nil {
		server.AddReceivingMiddleware(metrics.Middleware())
	}

	for _, item := range tools {
		item.Register(server)
	}

	return &Server{server: server}
}

// NewHandler wraps the MCP server in a stateless JSON-only streamable HTTP handler.
func NewHandler(server *Server) http.Handler {
	opts := new(mcp.StreamableHTTPOptions)
	opts.Stateless = true
	opts.JSONResponse = true

	return mcp.NewStreamableHTTPHandler(func(_ *http.Request) *mcp.Server {
		return server.server
	}, opts)
}
