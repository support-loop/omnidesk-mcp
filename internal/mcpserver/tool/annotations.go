package tool

import "github.com/modelcontextprotocol/go-sdk/mcp"

// ReadOnlyAnnotations returns the shared hints for read-only tools.
func ReadOnlyAnnotations(title string) *mcp.ToolAnnotations {
	destructive := false
	openWorld := true

	return &mcp.ToolAnnotations{
		DestructiveHint: &destructive,
		IdempotentHint:  true,
		OpenWorldHint:   &openWorld,
		ReadOnlyHint:    true,
		Title:           title,
	}
}
