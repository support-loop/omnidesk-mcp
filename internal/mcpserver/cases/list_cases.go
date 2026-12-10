package cases

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/tool"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/toolerr"
	"github.com/support-loop/omnidesk-mcp/internal/omnidesk"
)

const (
	statusOpen    = "open"
	statusWaiting = "waiting"
	statusClosed  = "closed"
	limitMin      = 1
	limitMax      = 100
	pageMin       = 1
	casesPageMax  = 500
)

type listCasesInput struct {
	Status    *string `json:"status,omitempty"     jsonschema:"filter by case status: open, waiting or closed; empty returns all statuses"`
	UserEmail *string `json:"user_email,omitempty" jsonschema:"filter by requester email; empty returns cases for all users"`
	Subject   *string `json:"subject,omitempty"    jsonschema:"filter by case subject; empty returns cases with any subject"`
	FromTime  *string `json:"from_time,omitempty"  jsonschema:"lower bound of the created_at range (date string or unix timestamp); empty means no lower bound"`
	ToTime    *string `json:"to_time,omitempty"    jsonschema:"upper bound of the created_at range (date string or unix timestamp); empty means no upper bound"`
	Sort      *string `json:"sort,omitempty"       jsonschema:"sort order; empty uses updated_at_desc; valid values: updated_at_desc, updated_at_asc, created_at_desc, created_at_asc, response_asc, response_desc, priority_desc, priority_asc, status_asc, status_desc"`
	Limit     *int    `json:"limit,omitempty"      jsonschema:"page size between 1 and 100; empty uses the API default of 100"`
	Page      *int    `json:"page,omitempty"       jsonschema:"page number between 1 and 500; empty uses the API default of 1"`
	Detail    *string `json:"detail,omitempty"     jsonschema:"output detail: concise (default) or detailed; detailed adds custom_fields, labels and rating fields"`
}

// caseConcise is the light case row (default detail).
type caseConcise struct {
	CaseID     int64  `json:"case_id"     jsonschema:"numeric case identifier"`
	CaseNumber string `json:"case_number" jsonschema:"human-readable case number"`
	Subject    string `json:"subject"     jsonschema:"case subject"`
	Status     string `json:"status"      jsonschema:"case status: open, waiting or closed"`
	Priority   string `json:"priority"    jsonschema:"case priority"`
	Channel    string `json:"channel"     jsonschema:"intake channel"`
	StaffID    int64  `json:"staff_id"    jsonschema:"assigned staff id, 0 when unassigned"`
	UserID     int64  `json:"user_id"     jsonschema:"requester user id"`
	GroupID    int64  `json:"group_id"    jsonschema:"assigned group id"`
	CreatedAt  string `json:"created_at"  jsonschema:"creation time"`
	UpdatedAt  string `json:"updated_at"  jsonschema:"last update time"`
}

// caseDetailed embeds the concise shape and adds the heavy fields.
type caseDetailed struct {
	caseConcise

	ChannelSource  string         `json:"channel_source,omitempty"   jsonschema:"channel source address"`
	Recipient      string         `json:"recipient,omitempty"        jsonschema:"recipient address"`
	Deleted        bool           `json:"deleted"                    jsonschema:"true when the case is deleted"`
	Spam           bool           `json:"spam"                       jsonschema:"true when the case is marked as spam"`
	ClosedAt       string         `json:"closed_at,omitempty"        jsonschema:"close time, dash when not closed"`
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

// caseMeta is the shared list envelope fields.
type caseMeta struct {
	Total int `json:"total"           jsonschema:"total cases matching the filters before pagination"`
	Page  int `json:"page,omitempty"  jsonschema:"requested page, omitted when the API default page was used"`
	Limit int `json:"limit,omitempty" jsonschema:"requested page size, omitted when the API default page size was used"`
}

type listCasesConciseOutput struct {
	caseMeta

	Cases []caseConcise `json:"cases" jsonschema:"page of case summaries matching the filters"`
}

type listCasesDetailedOutput struct {
	caseMeta

	Cases []caseDetailed `json:"cases" jsonschema:"page of full cases matching the filters"`
}

func (t *Tool) registerListCases(server *mcp.Server) {
	const title = "List cases"

	mcp.AddTool(server, &mcp.Tool{
		Meta:        nil,
		Annotations: tool.ReadOnlyAnnotations(title),
		Description: "List OmniDesk support cases (tickets) with optional filters by status, requester email, " +
			"subject and created_at range, sorted and paginated. " +
			"detail=concise (default) returns case summaries; detail=detailed adds custom_fields, labels, " +
			"rating and delivery fields. status accepts open, waiting or closed; page is 1-500; limit is 1-100; " +
			"use get_case for a single case and list_case_messages for the conversation including notes.",
		InputSchema:  nil,
		Name:         "list_cases",
		OutputSchema: nil,
		Title:        title,
		Icons:        nil,
	}, t.handleListCases)
}

func (t *Tool) handleListCases(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	in listCasesInput,
) (*mcp.CallToolResult, any, error) {
	if msg := validateListCasesInput(in); msg != "" {
		return toolerr.Error(msg), nil, nil
	}
	if msg := tool.ValidateDetail(in.Detail); msg != "" {
		return toolerr.Error(msg), nil, nil
	}

	result, err := t.client.ListCases(ctx, omnidesk.CaseListQuery{
		Page:      in.Page,
		Limit:     in.Limit,
		Status:    in.Status,
		UserEmail: in.UserEmail,
		Subject:   in.Subject,
		FromTime:  in.FromTime,
		ToTime:    in.ToTime,
		Sort:      in.Sort,
	})
	if err != nil {
		return toolerr.Error(describe(err)), nil, nil
	}

	meta := caseMeta{
		Total: result.Total,
		Page:  derefInt(in.Page),
		Limit: derefInt(in.Limit),
	}

	if tool.IsDetailed(in.Detail) {
		rows := make([]caseDetailed, 0, len(result.Items))
		for _, item := range result.Items {
			rows = append(rows, caseDetailed{
				caseConcise: caseConcise{
					CaseID:     int64(item.CaseID),
					CaseNumber: item.CaseNumber,
					Subject:    item.Subject,
					Status:     item.Status,
					Priority:   item.Priority,
					Channel:    item.Channel,
					StaffID:    int64(item.StaffID),
					UserID:     int64(item.UserID),
					GroupID:    int64(item.GroupID),
					CreatedAt:  item.CreatedAt,
					UpdatedAt:  item.UpdatedAt,
				},
				ChannelSource:  item.ChannelSource,
				Recipient:      item.Recipient,
				Deleted:        item.Deleted,
				Spam:           item.Spam,
				ClosedAt:       item.ClosedAt,
				LastResponseAt: item.LastResponseAt,
				ParentCaseID:   int64(item.ParentCaseID),
				LanguageID:     int64(item.LanguageID),
				CustomFields:   item.CustomFields,
				Labels:         idsToInt64(item.Labels),
				LockedLabels:   idsToInt64(item.LockedLabels),
				Rating:         item.Rating,
				RatingComment:  item.RatingComment,
				RatedStaffID:   int64(item.RatedStaffID),
			})
		}

		return nil, listCasesDetailedOutput{caseMeta: meta, Cases: rows}, nil
	}

	rows := make([]caseConcise, 0, len(result.Items))
	for _, item := range result.Items {
		rows = append(rows, caseConcise{
			CaseID:     int64(item.CaseID),
			CaseNumber: item.CaseNumber,
			Subject:    item.Subject,
			Status:     item.Status,
			Priority:   item.Priority,
			Channel:    item.Channel,
			StaffID:    int64(item.StaffID),
			UserID:     int64(item.UserID),
			GroupID:    int64(item.GroupID),
			CreatedAt:  item.CreatedAt,
			UpdatedAt:  item.UpdatedAt,
		})
	}

	return nil, listCasesConciseOutput{caseMeta: meta, Cases: rows}, nil
}

func validateListCasesInput(in listCasesInput) string {
	if in.Status != nil && *in.Status != "" &&
		*in.Status != statusOpen && *in.Status != statusWaiting && *in.Status != statusClosed {
		return "status must be one of open, waiting, closed"
	}
	if in.Limit != nil && (*in.Limit < limitMin || *in.Limit > limitMax) {
		return "limit must be between 1 and 100"
	}
	if in.Page != nil && (*in.Page < pageMin || *in.Page > casesPageMax) {
		return "page must be between 1 and 500"
	}

	return ""
}
