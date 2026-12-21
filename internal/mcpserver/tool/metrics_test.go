package tool_test

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/tool"
)

type echoInput struct {
	Value string `json:"value" jsonschema:"value to echo"`
}

// TestMiddlewareRecordsToolCall verifies the server-owned metrics middleware
// records a tools/call under the correct tool name and outcome. It also
// confirms the SDK hands the middleware the typed CallToolParamsRaw request,
// so a wrong type assertion (which would silently drop metrics) fails here.
func TestMiddlewareRecordsToolCall(t *testing.T) {
	t.Parallel()

	metrics := tool.NewMetrics()
	server := mcp.NewServer(&mcp.Implementation{Name: "metrics-test", Version: "0.0.0"}, nil)
	server.AddReceivingMiddleware(metrics.Middleware())
	mcp.AddTool(server, &mcp.Tool{Name: "echo", Title: "Echo", Description: "Echo the value"},
		func(_ context.Context, _ *mcp.CallToolRequest, in echoInput) (*mcp.CallToolResult, string, error) {
			return nil, in.Value, nil
		})

	client := mcp.NewClient(&mcp.Implementation{Name: "metrics-client", Version: "0.0.0"}, nil)
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(context.Background(), serverTransport, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	defer serverSession.Close()
	clientSession, err := client.Connect(context.Background(), clientTransport, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	defer clientSession.Close()

	_, err = clientSession.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "echo",
		Arguments: map[string]any{"value": "hi"},
	})
	if err != nil {
		t.Fatalf("call echo: %v", err)
	}

	if got := counterValue(t, "mcp_tool_calls_total", "echo", "ok"); got < 1 {
		t.Fatalf("mcp_tool_calls_total{tool=echo,outcome=ok} = %v, want >= 1", got)
	}

	// An unknown tool never reaches a registered handler. The SDK returns a
	// typed-nil *CallToolResult boxed in a non-nil Result interface, so the
	// client-supplied name must not become a new metric label series.
	_, err = clientSession.CallTool(context.Background(), &mcp.CallToolParams{Name: "does-not-exist"})
	if err == nil {
		t.Fatal("expected unknown tool error")
	}
	if got := counterValue(t, "mcp_tool_calls_total", "does-not-exist", "error"); got != 0 {
		t.Fatalf("unknown tool recorded mcp_tool_calls_total = %v, want 0", got)
	}
}

// counterValue reads the counter sample matching toolName and outcome from the
// default Prometheus registry, returning 0 when no such sample exists.
func counterValue(t *testing.T, name, toolName, outcome string) float64 {
	t.Helper()
	families, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		t.Fatalf("gather: %v", err)
	}
	for _, family := range families {
		if family.GetName() != name {
			continue
		}
		for _, metric := range family.GetMetric() {
			labels := make(map[string]string, len(metric.GetLabel()))
			for _, label := range metric.GetLabel() {
				labels[label.GetName()] = label.GetValue()
			}
			if labels["tool"] == toolName && labels["outcome"] == outcome {
				return metric.GetCounter().GetValue()
			}
		}
	}
	return 0
}
