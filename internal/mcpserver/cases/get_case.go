package cases

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/tool"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/toolerr"
	"github.com/support-loop/omnidesk-mcp/pkg/omnidesk"
)

// caseDetailMessagesLimit bounds the messages page embedded in detail=detailed.
// Agents page further via list_case_messages.
const caseDetailMessagesLimit = 20

type getCaseInput struct {
	CaseID int64   `json:"case_id"          jsonschema:"numeric case identifier from list_cases"`
	Detail *string `json:"detail,omitempty" jsonschema:"output detail: concise (default) or detailed; detailed adds custom_fields, labels, rating fields and the first 20 messages"`
}

// Validate rejects invalid get_case input before any HTTP call.
func (in getCaseInput) Validate() string {
	if in.CaseID <= 0 {
		return "case_id must be a positive integer"
	}
	if in.Detail != nil {
		switch *in.Detail {
		case "", tool.DetailConcise, tool.DetailDetailed:
		default:
			return detailInvalidMsg
		}
	}

	return ""
}

type getCaseConciseOutput struct {
	Case caseConcise `json:"case" jsonschema:"the requested case without heavy fields"`
}

// getCaseDetailedOutput reuses the shared detailed case shape and adds the
// bounded messages list (page 1, limit 20, order asc).
type getCaseDetailedOutput struct {
	Case               caseDetailed      `json:"case"                 jsonschema:"the requested case including custom_fields and labels"`
	Messages           []messageDetailed `json:"messages"             jsonschema:"first page of messages, oldest first, up to 20 rows"`
	MessagesTotalCount int               `json:"messages_total_count" jsonschema:"total messages on the case before pagination"`
}

func (t *Tool) registerGetCase(server *mcp.Server) {
	const title = "Get case"

	mcp.AddTool(server, &mcp.Tool{
		Meta:        nil,
		Annotations: tool.ReadOnlyAnnotations(title),
		Description: "Get one OmniDesk support case by case_id. " +
			"detail=concise (default, 1 API read) returns identity, status and timestamps; " +
			"detail=detailed (2 API reads) adds custom_fields, labels, locked_labels, rating and " +
			"delivery fields plus the first 20 messages (page=1, order=asc, oldest first) with " +
			"messages_total_count - use list_case_messages to page beyond the first 20. " +
			"case_id comes from list_cases.",
		InputSchema:  nil,
		Name:         "get_case",
		OutputSchema: nil,
		Title:        title,
		Icons:        nil,
	}, t.handleGetCase)
}

func (t *Tool) handleGetCase(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	in getCaseInput,
) (*mcp.CallToolResult, any, error) {
	if msg := in.Validate(); msg != "" {
		return toolerr.Error(msg), nil, nil
	}

	item, err := t.client.GetCase(ctx, omnidesk.ID(in.CaseID))
	if err != nil {
		return toolerr.Error(describe(err)), nil, nil
	}

	if !tool.IsDetailed(in.Detail) {
		return nil, getCaseConciseOutput{Case: newCaseConcise(item)}, nil
	}

	page := 1
	limit := caseDetailMessagesLimit
	order := orderAsc
	msgs, err := t.client.ListCaseMessages(ctx, omnidesk.ID(in.CaseID), omnidesk.MessageListQuery{
		Page:  &page,
		Limit: &limit,
		Order: &order,
	})
	if err != nil {
		return toolerr.Error(describe(err)), nil, nil
	}

	rows := make([]messageDetailed, 0, len(msgs.Items))
	for _, m := range msgs.Items {
		rows = append(rows, newMessageDetailed(m))
	}

	return nil, getCaseDetailedOutput{
		Case:               newCaseDetailed(item),
		Messages:           rows,
		MessagesTotalCount: msgs.Total,
	}, nil
}
