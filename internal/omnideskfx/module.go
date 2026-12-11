// Package omnideskfx wires the OmniDesk client into the Fx graph.
// The pure library lives in pkg/omnidesk; this package holds only Fx machinery.
package omnideskfx

import (
	"github.com/go-core-fx/logger"
	"github.com/support-loop/omnidesk-mcp/pkg/omnidesk"
	"go.uber.org/fx"
)

// Module wires the OmniDesk client. It has no background work.
func Module() fx.Option {
	return fx.Module(
		"omnidesk",
		logger.WithNamedLogger("omnidesk"),
		fx.Provide(omnidesk.NewClient),
	)
}
