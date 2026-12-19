package kb

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/tool"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/toolerr"
	"github.com/support-loop/omnidesk-mcp/pkg/omnidesk"
)

type getKBSectionInput struct {
	SectionID int64 `json:"section_id" jsonschema:"numeric section identifier from list_kb_sections"`
}

// Validate rejects invalid get_kb_section input before any HTTP call.
func (in getKBSectionInput) Validate() string {
	if in.SectionID <= 0 {
		return "section_id must be a positive integer"
	}

	return ""
}

type getKBSectionOutput struct {
	Section kbSectionDTO `json:"section" jsonschema:"the requested KB section including its category_id"`
}

func (t *Tool) registerGetKBSection(server *mcp.Server) {
	const title = "Get KB section"

	mcp.AddTool(server, &mcp.Tool{
		Meta:        nil,
		Annotations: tool.ReadOnlyAnnotations(title),
		Description: "Get one OmniDesk knowledge-base section by section_id with full fields " +
			"(section_id, category_id, section_title, section_description, active, created_at, updated_at). " +
			"section_id comes from list_kb_sections; category_id links back to the parent category. " +
			"This tool issues exactly one API read.",
		InputSchema:  nil,
		Name:         "get_kb_section",
		OutputSchema: nil,
		Title:        title,
		Icons:        nil,
	}, t.handleGetKBSection)
}

func (t *Tool) handleGetKBSection(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	in getKBSectionInput,
) (*mcp.CallToolResult, getKBSectionOutput, error) {
	var out getKBSectionOutput
	if msg := in.Validate(); msg != "" {
		return toolerr.Error(msg), out, nil
	}

	item, err := t.client.GetKBSection(ctx, omnidesk.ID(in.SectionID))
	if err != nil {
		return toolerr.Error(describe(err)), out, nil
	}

	return nil, getKBSectionOutput{Section: kbSectionDTO{
		SectionID:          int64(item.SectionID),
		CategoryID:         int64(item.CategoryID),
		SectionTitle:       item.SectionTitle,
		SectionDescription: item.SectionDescription,
		Active:             item.Active,
		CreatedAt:          item.CreatedAt,
		UpdatedAt:          item.UpdatedAt,
	}}, nil
}
