package kb

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/tool"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/toolerr"
	"github.com/support-loop/omnidesk-mcp/pkg/omnidesk"
)

type listKBSectionsInput struct {
	CategoryID int64 `json:"category_id"     jsonschema:"category id from list_kb_categories"`
	Limit      *int  `json:"limit,omitempty" jsonschema:"page size between 1 and 100; empty uses the API default"`
	Page       *int  `json:"page,omitempty"  jsonschema:"page number of at least 1; empty uses the API default"`
}

// Validate rejects invalid list_kb_sections input before any HTTP call.
func (in listKBSectionsInput) Validate() string {
	if in.CategoryID <= 0 {
		return "category_id must be a positive integer"
	}
	if in.Limit != nil && (*in.Limit < limitMin || *in.Limit > limitMax) {
		return limitInvalidMsg
	}
	if in.Page != nil && *in.Page < pageMin {
		return pageInvalidMsg
	}

	return ""
}

type kbSectionDTO struct {
	SectionID          int64  `json:"section_id"          jsonschema:"numeric section identifier"`
	CategoryID         int64  `json:"category_id"         jsonschema:"parent category id"`
	SectionTitle       string `json:"section_title"       jsonschema:"section title"`
	SectionDescription string `json:"section_description" jsonschema:"section description"`
	Active             bool   `json:"active"              jsonschema:"true when the section is active"`
	CreatedAt          string `json:"created_at"          jsonschema:"creation time"`
	UpdatedAt          string `json:"updated_at"          jsonschema:"last update time"`
}

type listKBSectionsOutput struct {
	Items      []kbSectionDTO `json:"items"       jsonschema:"page of KB sections inside the category"`
	TotalCount int            `json:"total_count" jsonschema:"total sections in the category before pagination"`
}

func (t *Tool) registerListKBSections(server *mcp.Server) {
	const title = "List KB sections"

	mcp.AddTool(server, &mcp.Tool{
		Meta:        nil,
		Annotations: tool.ReadOnlyAnnotations(title),
		Description: "List the sections of one OmniDesk knowledge-base category (category_id from " +
			"list_kb_categories), paginated. Returns section_id, category_id, section_title, " +
			"section_description, active, created_at and updated_at plus total_count. " +
			"limit is 1-100 and page is at least 1; both are optional. " +
			"Use list_kb_articles to list the articles inside a section.",
		InputSchema:  nil,
		Name:         "list_kb_sections",
		OutputSchema: nil,
		Title:        title,
		Icons:        nil,
	}, t.handleListKBSections)
}

func (t *Tool) handleListKBSections(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	in listKBSectionsInput,
) (*mcp.CallToolResult, listKBSectionsOutput, error) {
	var out listKBSectionsOutput
	if msg := in.Validate(); msg != "" {
		return toolerr.Error(msg), out, nil
	}

	categoryID := omnidesk.ID(in.CategoryID)
	result, err := t.client.ListKBSections(ctx, omnidesk.KBSectionListQuery{
		CategoryID: &categoryID,
		Page:       in.Page,
		Limit:      in.Limit,
	})
	if err != nil {
		return toolerr.Error(describe(err)), out, nil
	}

	rows := make([]kbSectionDTO, 0, len(result.Items))
	for _, item := range result.Items {
		rows = append(rows, kbSectionDTO{
			SectionID:          int64(item.SectionID),
			CategoryID:         int64(item.CategoryID),
			SectionTitle:       item.SectionTitle,
			SectionDescription: item.SectionDescription,
			Active:             item.Active,
			CreatedAt:          item.CreatedAt,
			UpdatedAt:          item.UpdatedAt,
		})
	}

	return nil, listKBSectionsOutput{Items: rows, TotalCount: result.Total}, nil
}
