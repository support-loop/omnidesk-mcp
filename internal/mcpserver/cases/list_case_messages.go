package cases

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/tool"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/toolerr"
	"github.com/support-loop/omnidesk-mcp/internal/omnidesk"
)

const (
	orderAsc  = "asc"
	orderDesc = "desc"
)

type listCaseMessagesInput struct {
	CaseID int64   `json:"case_id"          jsonschema:"numeric case identifier from list_cases"`
	Order  *string `json:"order,omitempty"  jsonschema:"message order: asc (oldest first, default) or desc (newest first)"`
	Limit  *int    `json:"limit,omitempty"  jsonschema:"page size between 1 and 100; empty uses the API default of 100"`
	Page   *int    `json:"page,omitempty"   jsonschema:"page number of 1 or more; empty uses the API default page"`
	Detail *string `json:"detail,omitempty" jsonschema:"output detail: concise (default) or detailed; detailed adds content_html"`
}

// messageConcise is the light message row (default detail).
type messageConcise struct {
	MessageID int64  `json:"message_id" jsonschema:"numeric message identifier"`
	Note      bool   `json:"note"       jsonschema:"true for internal notes; note rows are the case notes"`
	Content   string `json:"content"    jsonschema:"plain-text message body"`
	UserID    int64  `json:"user_id"    jsonschema:"requester user id, 0 for staff messages"`
	StaffID   int64  `json:"staff_id"   jsonschema:"staff id, 0 for requester messages"`
	CreatedAt string `json:"created_at" jsonschema:"creation time"`
	SentAt    string `json:"sent_at"    jsonschema:"send time, differs from created_at for scheduled messages"`
}

// messageDetailed embeds the concise shape and adds content_html.
type messageDetailed struct {
	messageConcise

	ContentHTML string `json:"content_html" jsonschema:"HTML message body, often the non-empty form of content"`
}

// messageMeta is the shared list envelope fields.
type messageMeta struct {
	Total int    `json:"total"           jsonschema:"total messages before pagination"`
	Page  int    `json:"page,omitempty"  jsonschema:"requested page, omitted when the API default page was used"`
	Limit int    `json:"limit,omitempty" jsonschema:"requested page size, omitted when the API default page size was used"`
	Order string `json:"order"           jsonschema:"effective message order: asc (default) or desc"`
}

type listCaseMessagesConciseOutput struct {
	messageMeta

	Messages []messageConcise `json:"messages" jsonschema:"page of messages without content_html"`
}

type listCaseMessagesDetailedOutput struct {
	messageMeta

	Messages []messageDetailed `json:"messages" jsonschema:"page of messages including content_html"`
}

func (t *Tool) registerListCaseMessages(server *mcp.Server) {
	const title = "List case messages"

	mcp.AddTool(server, &mcp.Tool{
		Meta:        nil,
		Annotations: tool.ReadOnlyAnnotations(title),
		Description: "List the message history of one OmniDesk case (requester and staff messages plus internal notes), " +
			"paginated with order asc (oldest first, default) or desc (newest first). " +
			"Every row exposes note=true/false: rows with note=true ARE the internal notes of the case, " +
			"so notes need no separate tool. detail=concise (default) omits content_html; " +
			"detail=detailed adds content_html per row. total counts messages before pagination.",
		InputSchema:  nil,
		Name:         "list_case_messages",
		OutputSchema: nil,
		Title:        title,
		Icons:        nil,
	}, t.handleListCaseMessages)
}

func (t *Tool) handleListCaseMessages(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	in listCaseMessagesInput,
) (*mcp.CallToolResult, any, error) {
	if msg := validateListCaseMessagesInput(in); msg != "" {
		return toolerr.Error(msg), nil, nil
	}
	if msg := tool.ValidateDetail(in.Detail); msg != "" {
		return toolerr.Error(msg), nil, nil
	}

	result, err := t.client.ListCaseMessages(ctx, omnidesk.ID(in.CaseID), omnidesk.MessageListQuery{
		Page:  in.Page,
		Limit: in.Limit,
		Order: in.Order,
	})
	if err != nil {
		return toolerr.Error(describe(err)), nil, nil
	}

	effectiveOrder := orderAsc
	if in.Order != nil && *in.Order != "" {
		effectiveOrder = *in.Order
	}
	meta := messageMeta{
		Total: result.Total,
		Page:  derefInt(in.Page),
		Limit: derefInt(in.Limit),
		Order: effectiveOrder,
	}

	if tool.IsDetailed(in.Detail) {
		rows := make([]messageDetailed, 0, len(result.Items))
		for _, item := range result.Items {
			rows = append(rows, messageDetailed{
				messageConcise: messageConcise{
					MessageID: int64(item.MessageID),
					Note:      item.Note,
					Content:   item.Content,
					UserID:    int64(item.UserID),
					StaffID:   int64(item.StaffID),
					CreatedAt: item.CreatedAt,
					SentAt:    item.SentAt,
				},
				ContentHTML: item.ContentHTML,
			})
		}

		return nil, listCaseMessagesDetailedOutput{messageMeta: meta, Messages: rows}, nil
	}

	rows := make([]messageConcise, 0, len(result.Items))
	for _, item := range result.Items {
		rows = append(rows, messageConcise{
			MessageID: int64(item.MessageID),
			Note:      item.Note,
			Content:   item.Content,
			UserID:    int64(item.UserID),
			StaffID:   int64(item.StaffID),
			CreatedAt: item.CreatedAt,
			SentAt:    item.SentAt,
		})
	}

	return nil, listCaseMessagesConciseOutput{messageMeta: meta, Messages: rows}, nil
}

func validateListCaseMessagesInput(in listCaseMessagesInput) string {
	if in.CaseID <= 0 {
		return "case_id must be a positive integer"
	}
	if in.Order != nil && *in.Order != "" && *in.Order != orderAsc && *in.Order != orderDesc {
		return "order must be asc or desc"
	}
	if in.Limit != nil && (*in.Limit < limitMin || *in.Limit > limitMax) {
		return "limit must be between 1 and 100"
	}
	if in.Page != nil && *in.Page < pageMin {
		return "page must be at least 1"
	}

	return ""
}
