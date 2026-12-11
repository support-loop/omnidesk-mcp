package omnidesk

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
)

const (
	casesPath     = "cases.json"
	caseEntity    = "case"
	messageEntity = "message"
)

// ListCases reads one page of cases: GET /api/cases.json.
func (c *Client) ListCases(ctx context.Context, q CaseListQuery) (ListResult[Case], error) {
	return ListEntities[Case](ctx, c, withQuery(casesPath, q.ToQuery()), caseEntity)
}

// GetCase reads a single case: GET /api/cases/[id].json.
func (c *Client) GetCase(ctx context.Context, caseID ID) (Case, error) {
	var raw json.RawMessage
	path := "cases/" + strconv.FormatInt(int64(caseID), 10) + ".json"
	if _, err := c.do(ctx, http.MethodGet, path, nil, &raw); err != nil {
		return Case{}, err
	}

	return decodeSingleEntity[Case](raw, caseEntity)
}

// ListCaseMessages reads one page of a case's messages: GET /api/cases/[id]/messages.json.
// Rows carry the note flag, so note rows are the case notes.
func (c *Client) ListCaseMessages(ctx context.Context, caseID ID, q MessageListQuery) (ListResult[Message], error) {
	path := "cases/" + strconv.FormatInt(int64(caseID), 10) + "/messages.json"

	return ListEntities[Message](ctx, c, withQuery(path, q.ToQuery()), messageEntity)
}

func withQuery(path string, values url.Values) string {
	if encoded := values.Encode(); encoded != "" {
		return path + "?" + encoded
	}

	return path
}
