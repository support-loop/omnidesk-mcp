// Package mcpserver assembles the MCP server and its HTTP bridge.
package mcpserver

import (
	"net/http"

	"github.com/go-core-fx/healthfx"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const implementationName = "omnidesk-mcp"

// Server is the MVP MCP server; no tools are registered in the spike.
type Server struct {
	server *mcp.Server
}

// NewServer creates the MCP server served through the HTTP bridge. The
// implementation version comes from healthfx.Version supplied by the Fx graph.
func NewServer(version healthfx.Version) *Server {
	return &Server{
		server: mcp.NewServer(&mcp.Implementation{
			Name:        implementationName,
			Title:       "",
			Description: "",
			Version:     version.Version,
			WebsiteURL:  "",
			Icons:       nil,
		}, nil),
	}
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
