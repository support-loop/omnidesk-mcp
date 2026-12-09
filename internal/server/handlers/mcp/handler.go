// Package mcp bridges the MCP streamable HTTP handler into the Fiber app.
package mcp

import (
	"net/http"

	"github.com/go-core-fx/fiberfx/handler"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver"
)

// Handler exposes the MCP endpoint over the existing Fiber serve command.
type Handler struct {
	httpHandler http.Handler
}

// New creates the MCP bridge handler; tools/list stays empty in the spike.
func New(server *mcpserver.Server) handler.Handler {
	return &Handler{
		httpHandler: mcpserver.NewHandler(server),
	}
}

// Register mounts the adapted net/http MCP handler on the router.
func (h *Handler) Register(r fiber.Router) {
	r.Post("/mcp", adaptor.HTTPHandler(h.httpHandler))
}
