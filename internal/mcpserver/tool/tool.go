// Package tool defines the registration contract shared by MCP tool groups.
package tool

import "github.com/modelcontextprotocol/go-sdk/mcp"

// Tool is a group of MCP tools that registers itself on a server.
type Tool interface {
	Register(server *mcp.Server)
}
