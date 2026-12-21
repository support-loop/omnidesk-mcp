package kb

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/tool"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/toolerr"
	"github.com/support-loop/omnidesk-mcp/pkg/omnidesk"
)

type getKBCategoryInput struct {
	CategoryID int64 `json:"category_id" jsonschema:"numeric category identifier from list_kb_categories"`
}

// Validate rejects invalid get_kb_category input before any HTTP call.
func (in getKBCategoryInput) Validate() string {
	if in.CategoryID <= 0 {
		return "category_id must be a positive integer"
	}

	return ""
}

type getKBCategoryOutput struct {
	Category kbCategoryDTO `json:"category" jsonschema:"the requested KB category"`
}

func (t *Tool) registerGetKBCategory(server *mcp.Server) {
	const title = "Get KB category"

	mcp.AddTool(server, &mcp.Tool{
		Meta:        nil,
		Annotations: tool.ReadOnlyAnnotations(title),
		Description: "Get one OmniDesk knowledge-base category by category_id with full fields " +
			"(category_id, category_title, active, created_at, updated_at). " +
			"category_id comes from list_kb_categories; this tool issues exactly one API read.",
		InputSchema:  nil,
		Name:         "get_kb_category",
		OutputSchema: nil,
		Title:        title,
		Icons:        nil,
	}, t.handleGetKBCategory)
}

func (t *Tool) handleGetKBCategory(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	in getKBCategoryInput,
) (*mcp.CallToolResult, getKBCategoryOutput, error) {
	var out getKBCategoryOutput
	if msg := in.Validate(); msg != "" {
		return toolerr.Error(msg), out, nil
	}

	item, err := t.client.GetKBCategory(ctx, omnidesk.ID(in.CategoryID))
	if err != nil {
		return toolerr.Error(describe(err)), out, nil
	}

	return nil, getKBCategoryOutput{Category: kbCategoryDTO{
		CategoryID:    int64(item.CategoryID),
		CategoryTitle: item.CategoryTitle,
		Active:        item.Active,
		CreatedAt:     item.CreatedAt,
		UpdatedAt:     item.UpdatedAt,
	}}, nil
}
