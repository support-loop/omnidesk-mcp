package mcpserver

import (
	"github.com/go-core-fx/logger"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/cases"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/kb"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/tool"
	"go.uber.org/fx"
)

// Module wires the MCP server. It has no background work; the server is
// provided so consumers receive it from the Fx graph instead of building it.
// Domain tool groups register into the mcp_tools group consumed by NewServer.
// The tool metrics collector is provided privately here; promauto registers it
// once per process, so NewServer receives the single shared instance.
func Module() fx.Option {
	return fx.Module(
		"mcpserver",
		logger.WithNamedLogger("mcpserver"),
		fx.Options(
			cases.Module(),
			kb.Module(),
		),
		fx.Provide(tool.NewMetrics, fx.Private),
		fx.Provide(fx.Annotate(
			NewServer,
			fx.ParamTags("", `group:"mcp_tools"`, ""),
		)),
	)
}
