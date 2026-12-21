package kb

import (
	"github.com/go-core-fx/logger"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver/tool"
	"go.uber.org/fx"
)

// Module registers the KB tool group into the mcp_tools Fx group.
func Module() fx.Option {
	return fx.Module(
		"kb",
		logger.WithNamedLogger("kb"),
		fx.Provide(fx.Annotate(
			New,
			fx.As(new(tool.Tool)),
			fx.ResultTags(`group:"mcp_tools"`),
		)),
	)
}
