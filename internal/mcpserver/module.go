package mcpserver

import (
	"github.com/go-core-fx/logger"
	"go.uber.org/fx"
)

// Module wires the MCP server. It has no background work; the server is
// provided so consumers receive it from the Fx graph instead of building it.
func Module() fx.Option {
	return fx.Module(
		"mcpserver",
		logger.WithNamedLogger("mcpserver"),
		fx.Provide(NewServer),
	)
}
