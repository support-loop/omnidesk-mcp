// Package cases implements the cases read tools over the OmniDesk client.
package cases

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/omnideskerr"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/toolerr"
	"github.com/support-loop/omnidesk-mcp/pkg/omnidesk"
)

// detailInvalidMsg is the model-facing rejection for an unknown detail value.
const detailInvalidMsg = "detail must be concise or detailed"

// Tool registers the cases read tools on an MCP server.
type Tool struct {
	client *omnidesk.Client
}

// New builds the cases tool group on top of the shared OmniDesk client.
func New(client *omnidesk.Client) *Tool {
	return &Tool{client: client}
}

// Register adds every cases tool to the server.
func (t *Tool) Register(server *mcp.Server) {
	t.registerListCases(server)
	t.registerGetCase(server)
	t.registerListCaseMessages(server)
}

// describe maps the OmniDesk error taxonomy to a model-facing message.
// Tool handlers return it inside an IsError result; the Go error channel
// stays reserved for protocol failures.
func describe(err error) string {
	return toolerr.Describe(err, omnideskerr.Taxonomy())
}

func derefInt(value *int) int {
	if value == nil {
		return 0
	}

	return *value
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

// newCaseConcise maps the wire case to the light row shared by list_cases and
// get_case (default detail).
func newCaseConcise(item omnidesk.Case) caseConcise {
	return caseConcise{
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
		ClosedAt:   item.ClosedAt,
		UpdatedAt:  item.UpdatedAt,
	}
}

// newCaseDetailed maps the wire case to the heavy row (detail=detailed).
func newCaseDetailed(item omnidesk.Case) caseDetailed {
	return caseDetailed{
		caseConcise:    newCaseConcise(item),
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
	}
}

// newMessageConcise maps the wire message to the light row (default detail).
func newMessageConcise(item omnidesk.Message) messageConcise {
	return messageConcise{
		MessageID: int64(item.MessageID),
		Note:      item.Note,
		Content:   item.Content,
		UserID:    int64(item.UserID),
		StaffID:   int64(item.StaffID),
		CreatedAt: item.CreatedAt,
		SentAt:    item.SentAt,
	}
}

// newMessageDetailed maps the wire message to the heavy row (detail=detailed),
// shared by list_case_messages and the get_case embedded messages.
func newMessageDetailed(item omnidesk.Message) messageDetailed {
	return messageDetailed{
		messageConcise: newMessageConcise(item),
		ContentHTML:    item.ContentHTML,
	}
}
