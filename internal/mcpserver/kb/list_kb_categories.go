package kb

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/tool"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/toolerr"
	"github.com/support-loop/omnidesk-mcp/pkg/omnidesk"
)

type listKBCategoriesInput struct {
	Limit *int `json:"limit,omitempty" jsonschema:"page size between 1 and 100; empty uses the API default"`
	Page  *int `json:"page,omitempty"  jsonschema:"page number of at least 1; empty uses the API default"`
}

// Validate rejects invalid list_kb_categories input before any HTTP call.
func (in listKBCategoriesInput) Validate() string {
	if in.Limit != nil && (*in.Limit < limitMin || *in.Limit > limitMax) {
		return limitInvalidMsg
	}
	if in.Page != nil && *in.Page < pageMin {
		return pageInvalidMsg
	}

	return ""
}

type kbCategoryDTO struct {
	CategoryID    int64  `json:"category_id"    jsonschema:"numeric category identifier"`
	CategoryTitle string `json:"category_title" jsonschema:"category title"`
	Active        bool   `json:"active"         jsonschema:"true when the category is active"`
	CreatedAt     string `json:"created_at"     jsonschema:"creation time"`
	UpdatedAt     string `json:"updated_at"     jsonschema:"last update time"`
}

type listKBCategoriesOutput struct {
	Items      []kbCategoryDTO `json:"items"       jsonschema:"page of KB categories"`
	TotalCount int             `json:"total_count" jsonschema:"total categories matching the request before pagination"`
}

func (t *Tool) registerListKBCategories(server *mcp.Server) {
	const title = "List KB categories"

	mcp.AddTool(server, &mcp.Tool{
		Meta:        nil,
		Annotations: tool.ReadOnlyAnnotations(title),
		Description: "List OmniDesk knowledge-base categories, paginated. " +
			"Returns category_id, category_title, active, created_at and updated_at plus total_count. " +
			"limit is 1-100 and page is at least 1; both are optional. " +
			"Use list_kb_sections to list the sections inside a category.",
		InputSchema:  nil,
		Name:         "list_kb_categories",
		OutputSchema: nil,
		Title:        title,
		Icons:        nil,
	}, t.handleListKBCategories)
}

func (t *Tool) handleListKBCategories(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	in listKBCategoriesInput,
) (*mcp.CallToolResult, listKBCategoriesOutput, error) {
	var out listKBCategoriesOutput
	if msg := in.Validate(); msg != "" {
		return toolerr.Error(msg), out, nil
	}

	result, err := t.client.ListKBCategories(ctx, omnidesk.KBCategoryListQuery{
		Page:  in.Page,
		Limit: in.Limit,
	})
	if err != nil {
		return toolerr.Error(describe(err)), out, nil
	}

	rows := make([]kbCategoryDTO, 0, len(result.Items))
	for _, item := range result.Items {
		rows = append(rows, kbCategoryDTO{
			CategoryID:    int64(item.CategoryID),
			CategoryTitle: item.CategoryTitle,
			Active:        item.Active,
			CreatedAt:     item.CreatedAt,
			UpdatedAt:     item.UpdatedAt,
		})
	}

	return nil, listKBCategoriesOutput{Items: rows, TotalCount: result.Total}, nil
}
