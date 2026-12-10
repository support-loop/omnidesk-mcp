// Package cases implements the cases read tools over the OmniDesk client.
package cases

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/omnideskerr"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/toolerr"
	"github.com/support-loop/omnidesk-mcp/internal/omnidesk"
)

// Tool registers the cases read tools on an MCP server.
type Tool struct {
	client *omnidesk.Client
}

// New builds the cases tool group on top of the shared OmniDesk client.
func New(client *omnidesk.Client) *Tool {
	return &Tool{client: client}
}

// Register adds every cases tool to the server.
func (t *Tool) Register(server *mcp.Server) {
	t.registerListCases(server)
	t.registerGetCase(server)
	t.registerListCaseMessages(server)
}

// describe maps the OmniDesk error taxonomy to a model-facing message.
// Tool handlers return it inside an IsError result; the Go error channel
// stays reserved for protocol failures.
func describe(err error) string {
	return toolerr.Describe(err, omnideskerr.Taxonomy())
}

func derefInt(value *int) int {
	if value == nil {
		return 0
	}

	return *value
}

// idsToInt64 converts wire IDs to plain int64 for tool output structs.
func idsToInt64(ids []omnidesk.ID) []int64 {
	if ids == nil {
		return nil
	}
	out := make([]int64, len(ids))
	for i, id := range ids {
		out[i] = int64(id)
	}

	return out
}
