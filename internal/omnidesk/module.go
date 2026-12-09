package omnidesk

import (
	"github.com/go-core-fx/logger"
	"go.uber.org/fx"
)

// Module wires the OmniDesk client. It has no background work.
func Module() fx.Option {
	return fx.Module(
		"omnidesk",
		logger.WithNamedLogger("omnidesk"),
		fx.Provide(NewClient),
	)
}
