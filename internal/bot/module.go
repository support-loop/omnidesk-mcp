package bot

import (
	"github.com/go-core-fx/logger"
	"github.com/go-core-fx/telegofx"
	"github.com/support-loop/omnidesk-mcp/internal/bot/handler"
	"github.com/support-loop/omnidesk-mcp/internal/bot/handlers/start"
	"go.uber.org/fx"
)

// Module wires the bot's business logic: the command handlers and their
// registration on the shared telegofx router. The Telegram transport (HTTP
// client and telegofx options) lives in the telegram module.
func Module() fx.Option {
	return fx.Module(
		"bot",
		logger.WithNamedLogger("bot"),
		fx.Provide(
			fx.Annotate(start.New, fx.ResultTags(`group:"handlers"`)),
		),
		fx.Invoke(
			fx.Annotate(
				func(handlers []handler.Handler, r *telegofx.Router) {
					for _, h := range handlers {
						h.Register(r)
					}
				},
				fx.ParamTags(`group:"handlers"`),
			),
		),
	)
}
