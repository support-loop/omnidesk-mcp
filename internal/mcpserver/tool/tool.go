// Package tool defines the registration contract shared by MCP tool groups.
package tool

import "github.com/modelcontextprotocol/go-sdk/mcp"

// Tool is a group of MCP tools that registers itself on a server. The server
// owns metrics through its middleware, so registration needs only the server.
type Tool interface {
	Register(server *mcp.Server)
}
