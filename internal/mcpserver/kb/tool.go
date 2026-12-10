// Package kb implements the knowledge-base read tools over the OmniDesk client.
package kb

import (
	"fmt"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/omnideskerr"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/toolerr"
	"github.com/support-loop/omnidesk-mcp/internal/omnidesk"
)

const (
	minSearchLen = 3
	limitMin     = 1
	limitMax     = 100
	pageMin      = 1
)

// Tool registers the KB read tools on an MCP server.
type Tool struct {
	client *omnidesk.Client
}

// New builds the KB tool group on top of the shared OmniDesk client.
func New(client *omnidesk.Client) *Tool {
	return &Tool{client: client}
}

// Register adds every KB read tool to the server.
func (t *Tool) Register(server *mcp.Server) {
	t.registerListKBCategories(server)
	t.registerListKBSections(server)
	t.registerListKBArticles(server)
	t.registerGetKBArticle(server)
	t.registerGetKBCategory(server)
	t.registerGetKBSection(server)
	t.registerGetKBArticleHierarchy(server)
}

// describe maps the OmniDesk error taxonomy to a model-facing message.
// Tool handlers return it inside an IsError result; the Go error channel
// stays reserved for protocol failures.
func describe(err error) string {
	return toolerr.Describe(err, omnideskerr.Taxonomy())
}

// validateLimitPage checks optional limit/page before any HTTP call and
// returns a rejection message, or "" when the values are acceptable.
func validateLimitPage(limit, page *int) string {
	if limit != nil && (*limit < limitMin || *limit > limitMax) {
		return fmt.Sprintf("limit must be between %d and %d", limitMin, limitMax)
	}
	if page != nil && *page < pageMin {
		return fmt.Sprintf("page must be >= %d", pageMin)
	}

	return ""
}

// validateSearch rejects non-empty searches shorter than the OmniDesk
// minimum before any HTTP call. nil means absent.
func validateSearch(search *string) string {
	if search == nil || *search == "" {
		return ""
	}
	if utf8.RuneCountInString(*search) < minSearchLen {
		return fmt.Sprintf("search must be at least %d characters", minSearchLen)
	}

	return ""
}

// validateSort rejects sort values outside the OmniDesk enum. nil means absent.
func validateSort(sort *string) string {
	if sort == nil {
		return ""
	}

	switch *sort {
	case "", "id_desc", "id_asc", "created_at_desc", "created_at_asc", "manual_order":
		return ""
	default:
		return "sort must be one of id_desc, id_asc, created_at_desc, created_at_asc, manual_order"
	}
}

// optionalID maps a non-positive or absent tool input to a nil query pointer.
func optionalID(value *int64) *omnidesk.ID {
	if value == nil || *value <= 0 {
		return nil
	}
	id := omnidesk.ID(*value)

	return &id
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
