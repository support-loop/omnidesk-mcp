package tool

import (
	"context"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

const (
	metricsNamespace = "mcp"
	metricsSubsystem = "tool"
	// methodCallTool is the JSON-RPC method this middleware records. The SDK
	// constant is unexported, so the wire string is repeated here.
	methodCallTool = "tools/call"
)

// Metrics collects Prometheus metrics for MCP tool calls.
//
// The metric vectors are registered on the default registry via promauto
// (fiberfx scrapes it), so NewMetrics must run once per process. The mcpserver
// module provides it through Fx and attaches Middleware to the server, so tool
// groups stay metrics-unaware and every call is recorded at a single point.
type Metrics struct {
	calls    *prometheus.CounterVec
	duration *prometheus.HistogramVec
}

// NewMetrics creates the MCP tool metrics.
//
//	metrics := tool.NewMetrics()
//	server.AddReceivingMiddleware(metrics.Middleware())
func NewMetrics() *Metrics {
	return &Metrics{
		calls: promauto.NewCounterVec(prometheus.CounterOpts{
			Namespace: metricsNamespace,
			Subsystem: metricsSubsystem,
			Name:      "calls_total",
			Help:      "Total MCP tool calls by tool name and outcome (ok|error).",
		}, []string{"tool", "outcome"}),
		duration: promauto.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: metricsNamespace,
			Subsystem: metricsSubsystem,
			Name:      "duration_seconds",
			Help:      "MCP tool call duration in seconds by tool name.",
			Buckets:   prometheus.DefBuckets,
		}, []string{"tool"}),
	}
}

// Record observes one tool call: the duration histogram and the outcome
// counter. outcome is "ok" or "error".
func (m *Metrics) Record(name, outcome string, elapsed time.Duration) {
	m.duration.WithLabelValues(name).Observe(elapsed.Seconds())
	m.calls.WithLabelValues(name, outcome).Inc()
}

// Middleware returns a receiving middleware that records metrics for every
// tools/call request at a single point owned by the server. The typed request
// is already parsed by the SDK, so the tool name comes from CallToolParamsRaw
// and the outcome from the CallToolResult. Handlers stay metrics-unaware.
func (m *Metrics) Middleware() mcp.Middleware {
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if method != methodCallTool {
				return next(ctx, method, req)
			}
			params, ok := req.GetParams().(*mcp.CallToolParamsRaw)
			if !ok {
				return next(ctx, method, req)
			}
			start := time.Now()
			result, err := next(ctx, method, req)
			// A nil result means the call never reached a registered tool (unknown
			// tool or protocol error). The SDK boxes a typed-nil *CallToolResult in
			// a non-nil Result interface, so both the interface and the concrete
			// pointer must be checked. Skipping it keeps label cardinality bounded
			// to known tool names instead of client-supplied ones.
			if callResult, isCall := result.(*mcp.CallToolResult); result == nil || (isCall && callResult == nil) {
				return result, err
			}
			outcome := "ok"
			if err != nil {
				outcome = "error"
			} else if callResult, isCall := result.(*mcp.CallToolResult); isCall && callResult.IsError {
				outcome = "error"
			}
			m.Record(params.Name, outcome, time.Since(start))

			return result, err
		}
	}
}
