package cases

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/tool"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/toolerr"
	"github.com/support-loop/omnidesk-mcp/internal/omnidesk"
)

type getCaseInput struct {
	CaseID int64   `json:"case_id"          jsonschema:"numeric case identifier from list_cases"`
	Detail *string `json:"detail,omitempty" jsonschema:"output detail: concise (default) or detailed; detailed adds custom_fields, labels and rating fields"`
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

type getCaseConciseOutput struct {
	Case getCaseConcise `json:"case" jsonschema:"the requested case without heavy fields"`
}

type getCaseDetailedOutput struct {
	Case getCaseDetailed `json:"case" jsonschema:"the requested case including custom_fields and labels"`
}

func (t *Tool) registerGetCase(server *mcp.Server) {
	const title = "Get case"

	mcp.AddTool(server, &mcp.Tool{
		Meta:        nil,
		Annotations: tool.ReadOnlyAnnotations(title),
		Description: "Get one OmniDesk support case by case_id. " +
			"detail=concise (default) returns identity, status and timestamps; detail=detailed adds " +
			"custom_fields, labels, locked_labels, rating and delivery fields. " +
			"case_id comes from list_cases; use list_case_messages for the conversation including notes.",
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
	if tool.IsDetailed(in.Detail) {
		return nil, getCaseDetailedOutput{Case: getCaseDetailed{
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
		}}, nil
	}

	return nil, getCaseConciseOutput{Case: concise}, nil
}
