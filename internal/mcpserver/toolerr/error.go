// Package toolerr converts tool-layer failures into MCP error results.
// It stays free of domain imports; callers supply a Taxonomy of sentinel errors.
package toolerr

import (
	"errors"
	"fmt"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Taxonomy carries domain sentinel errors and quota extraction so Describe
// can map failures without importing a domain package.
type Taxonomy struct {
	Auth        error
	NotFound    error
	Validation  error
	RateLimited error
	Envelope    error
	Upstream    error
	// RateLimit extracts retry-after and calls-left when the error carries quota info.
	RateLimit func(err error) (retryAfter time.Duration, callsLeft int, ok bool)
}

const rateLimitMsg = "omnidesk rate limit exceeded"

// Error builds a CallToolResult that reports msg to the model as a tool error.
// Domain errors are mapped to messages by Describe; the Go error channel
// stays reserved for protocol failures.
func Error(msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Meta:              nil,
		Content:           []mcp.Content{&mcp.TextContent{Meta: nil, Text: msg, Annotations: nil}},
		StructuredContent: nil,
		IsError:           true,
		InputRequests:     nil,
		RequestState:      "",
	}
}

// Describe maps a domain error taxonomy to an agent-actionable message.
// Domain packages add only their own context (e.g. hierarchy stage ids) on top.
func Describe(err error, tax Taxonomy) string {
	switch {
	case errors.Is(err, tax.Auth):
		return "omnidesk authentication failed; check OMNIDESK__STAFF_EMAIL and OMNIDESK__API_KEY"
	case errors.Is(err, tax.NotFound):
		return "omnidesk: not found"
	case errors.Is(err, tax.RateLimited):
		return describeRateLimited(err, tax)
	case errors.Is(err, tax.Validation):
		return "omnidesk rejected the request: " + err.Error()
	case errors.Is(err, tax.Envelope):
		return "omnidesk response envelope invalid: " + err.Error()
	case errors.Is(err, tax.Upstream):
		return "omnidesk upstream error: " + err.Error()
	default:
		return err.Error()
	}
}

func describeRateLimited(err error, tax Taxonomy) string {
	if tax.RateLimit == nil {
		return rateLimitMsg
	}

	retryAfter, callsLeft, ok := tax.RateLimit(err)
	if !ok {
		return rateLimitMsg
	}

	switch {
	case retryAfter > 0 && callsLeft > 0:
		return fmt.Sprintf("%s; retry after %s; %d calls left", rateLimitMsg, retryAfter, callsLeft)
	case retryAfter > 0:
		return fmt.Sprintf("%s; retry after %s", rateLimitMsg, retryAfter)
	case callsLeft > 0:
		return fmt.Sprintf("%s; %d calls left", rateLimitMsg, callsLeft)
	default:
		return rateLimitMsg
	}
}
