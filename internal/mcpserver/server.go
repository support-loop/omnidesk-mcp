// Package mcpserver assembles the MCP server and its HTTP bridge.
package mcpserver

import (
	"net/http"

	"github.com/go-core-fx/healthfx"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/tool"
)

const implementationName = "omnidesk-mcp"

// Server is the MVP MCP server; tools arrive from the mcp_tools Fx group.
type Server struct {
	server *mcp.Server
}

// NewServer creates the MCP server served through the HTTP bridge. The
// implementation version comes from healthfx.Version supplied by the Fx graph;
// tools are the registered mcp_tools groups.
func NewServer(version healthfx.Version, tools []tool.Tool) *Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:        implementationName,
		Title:       "",
		Description: "",
		Version:     version.Version,
		WebsiteURL:  "",
		Icons:       nil,
	}, nil)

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
