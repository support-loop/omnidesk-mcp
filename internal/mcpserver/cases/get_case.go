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

// getCaseConcise is the light single-case shape (default detail).
type getCaseConcise struct {
	CaseID     int64  `json:"case_id"     jsonschema:"numeric case identifier"`
	CaseNumber string `json:"case_number" jsonschema:"human-readable case number"`
	Subject    string `json:"subject"     jsonschema:"case subject"`
	Status     string `json:"status"      jsonschema:"case status: open, waiting or closed"`
	Priority   string `json:"priority"    jsonschema:"case priority"`
	Channel    string `json:"channel"     jsonschema:"intake channel"`
	UserID     int64  `json:"user_id"     jsonschema:"requester user id"`
	StaffID    int64  `json:"staff_id"    jsonschema:"assigned staff id, 0 when unassigned"`
	GroupID    int64  `json:"group_id"    jsonschema:"assigned group id"`
	CreatedAt  string `json:"created_at"  jsonschema:"creation time"`
	ClosedAt   string `json:"closed_at"   jsonschema:"close time, dash when not closed"`
	UpdatedAt  string `json:"updated_at"  jsonschema:"last update time"`
}

// getCaseDetailed embeds the concise shape and adds the heavy fields.
type getCaseDetailed struct {
	getCaseConcise

	ChannelSource  string         `json:"channel_source,omitempty"   jsonschema:"channel source address"`
	Recipient      string         `json:"recipient,omitempty"        jsonschema:"recipient address"`
	Deleted        bool           `json:"deleted"                    jsonschema:"true when the case is deleted"`
	Spam           bool           `json:"spam"                       jsonschema:"true when the case is marked as spam"`
	LastResponseAt string         `json:"last_response_at,omitempty" jsonschema:"last response time"`
	ParentCaseID   int64          `json:"parent_case_id,omitempty"   jsonschema:"parent case id, 0 when not a child case"`
	LanguageID     int64          `json:"language_id,omitempty"      jsonschema:"case language id"`
	CustomFields   map[string]any `json:"custom_fields,omitempty"    jsonschema:"custom field values keyed by field id"`
	Labels         []int64        `json:"labels,omitempty"           jsonschema:"label ids"`
	LockedLabels   []int64        `json:"locked_labels,omitempty"    jsonschema:"label ids locked by rules and SLA"`
	Rating         string         `json:"rating,omitempty"           jsonschema:"customer rating"`
	RatingComment  string         `json:"rating_comment,omitempty"   jsonschema:"rating comment"`
	RatedStaffID   int64          `json:"rated_staff_id,omitempty"   jsonschema:"staff id that received the rating"`
}

// caseDetailMessageRow is one message embedded in detail=detailed get_case.
type caseDetailMessageRow struct {
	MessageID   int64  `json:"message_id"   jsonschema:"numeric message identifier"`
	UserID      int64  `json:"user_id"      jsonschema:"requester user id, 0 for staff messages"`
	StaffID     int64  `json:"staff_id"     jsonschema:"staff id, 0 for requester messages"`
	Content     string `json:"content"      jsonschema:"plain-text message body"`
	ContentHTML string `json:"content_html" jsonschema:"HTML message body"`
	Note        bool   `json:"note"         jsonschema:"true for internal notes; note rows are the case notes"`
	CreatedAt   string `json:"created_at"   jsonschema:"creation time"`
}

type getCaseConciseOutput struct {
	Case getCaseConcise `json:"case" jsonschema:"the requested case without heavy fields"`
}

// getCaseDetailedOutput embeds the concise case shape via getCaseDetailed and
// adds the bounded messages list (page 1, limit 20, order asc).
type getCaseDetailedOutput struct {
	Case               getCaseDetailed        `json:"case"                 jsonschema:"the requested case including custom_fields and labels"`
	Messages           []caseDetailMessageRow `json:"messages"             jsonschema:"first page of messages, oldest first, up to 20 rows"`
	MessagesTotalCount int                    `json:"messages_total_count" jsonschema:"total messages on the case before pagination"`
}

func (t *Tool) registerGetCase(server *mcp.Server) {
	const title = "Get case"

	tool.AddTool(server, &mcp.Tool{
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
	if in.CaseID <= 0 {
		return toolerr.Error("case_id must be a positive integer"), nil, nil
	}
	if msg := tool.ValidateDetail(in.Detail); msg != "" {
		return toolerr.Error(msg), nil, nil
	}

	item, err := t.client.GetCase(ctx, omnidesk.ID(in.CaseID))
	if err != nil {
		return toolerr.Error(describe(err)), nil, nil
	}

	concise := getCaseConcise{
		CaseID:     int64(item.CaseID),
		CaseNumber: item.CaseNumber,
		Subject:    item.Subject,
		Status:     item.Status,
		Priority:   item.Priority,
		Channel:    item.Channel,
		UserID:     int64(item.UserID),
		StaffID:    int64(item.StaffID),
		GroupID:    int64(item.GroupID),
		CreatedAt:  item.CreatedAt,
		ClosedAt:   item.ClosedAt,
		UpdatedAt:  item.UpdatedAt,
	}
	if !tool.IsDetailed(in.Detail) {
		return nil, getCaseConciseOutput{Case: concise}, nil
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

	rows := make([]caseDetailMessageRow, 0, len(msgs.Items))
	for _, m := range msgs.Items {
		rows = append(rows, caseDetailMessageRow{
			MessageID:   int64(m.MessageID),
			UserID:      int64(m.UserID),
			StaffID:     int64(m.StaffID),
			Content:     m.Content,
			ContentHTML: m.ContentHTML,
			Note:        m.Note,
			CreatedAt:   m.CreatedAt,
		})
	}

	return nil, getCaseDetailedOutput{
		Case: getCaseDetailed{
			getCaseConcise: concise,
			ChannelSource:  item.ChannelSource,
			Recipient:      item.Recipient,
			Deleted:        item.Deleted,
			Spam:           item.Spam,
			LastResponseAt: item.LastResponseAt,
			ParentCaseID:   int64(item.ParentCaseID),
			LanguageID:     int64(item.LanguageID),
			CustomFields:   item.CustomFields,
			Labels:         idsToInt64(item.Labels),
			LockedLabels:   idsToInt64(item.LockedLabels),
			Rating:         item.Rating,
			RatingComment:  item.RatingComment,
			RatedStaffID:   int64(item.RatedStaffID),
		},
		Messages:           rows,
		MessagesTotalCount: msgs.Total,
	}, nil
}
