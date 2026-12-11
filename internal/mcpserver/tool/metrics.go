package tool

import (
	"context"
	"errors"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/prometheus/client_golang/prometheus"
)

// sharedToolCalls returns the process-wide mcp_tool_calls_total vector,
// registering it on the default registry on first use (fiberfx scrapes the
// default registry). Subsequent calls return the already-registered vector.
// No package-level vars: gochecknoglobals forbids them outside error sentinels.
func sharedToolCalls() *prometheus.CounterVec {
	vec := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "mcp_tool_calls_total",
		Help: "Total MCP tool calls by tool name and outcome (ok|error).",
	}, []string{"tool", "outcome"})
	if err := prometheus.Register(vec); err != nil {
		if are, registered := errors.AsType[prometheus.AlreadyRegisteredError](err); registered {
			if existing, typeOK := are.ExistingCollector.(*prometheus.CounterVec); typeOK {
				return existing
			}
		}
		panic(err)
	}

	return vec
}

// sharedToolDuration returns the process-wide mcp_tool_duration_seconds
// histogram vector; same first-register / reuse contract as sharedToolCalls.
func sharedToolDuration() *prometheus.HistogramVec {
	vec := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "mcp_tool_duration_seconds",
		Help:    "MCP tool call duration in seconds by tool name.",
		Buckets: prometheus.DefBuckets,
	}, []string{"tool"})
	if err := prometheus.Register(vec); err != nil {
		if are, registered := errors.AsType[prometheus.AlreadyRegisteredError](err); registered {
			if existing, typeOK := are.ExistingCollector.(*prometheus.HistogramVec); typeOK {
				return existing
			}
		}
		panic(err)
	}

	return vec
}

// AddTool registers a tool on the server and records usage metrics at a
// single choke point. outcome=error when the handler returns a Go error or
// an IsError CallToolResult. Metrics do not alter tool behavior or schemas.
func AddTool[In, Out any](server *mcp.Server, t *mcp.Tool, h mcp.ToolHandlerFor[In, Out]) {
	name := t.Name
	calls := sharedToolCalls()
	duration := sharedToolDuration()
	mcp.AddTool(server, t, func(
		ctx context.Context,
		req *mcp.CallToolRequest,
		in In,
	) (*mcp.CallToolResult, Out, error) {
		start := time.Now()
		result, out, err := h(ctx, req, in)
		duration.WithLabelValues(name).Observe(time.Since(start).Seconds())
		outcome := "ok"
		if err != nil || (result != nil && result.IsError) {
			outcome = "error"
		}
		calls.WithLabelValues(name, outcome).Inc()

		return result, out, err
	})
}
