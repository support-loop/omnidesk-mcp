package mcpserver_test

import (
	"testing"

	"github.com/go-core-fx/healthfx"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

func TestModuleProvidesServer(t *testing.T) {
	t.Parallel()

	app := fx.New(
		fx.Supply(healthfx.Version{
			Version:   "v1.2.3",
			ReleaseID: 1,
			BuildDate: "2026-12-09",
			GitCommit: "abc",
			GoVersion: "go1.26",
		}),
		fx.Supply(zap.NewNop()),
		mcpserver.Module(),
		fx.Invoke(func(*mcpserver.Server) {}),
	)
	if err := app.Err(); err != nil {
		t.Fatalf("fx graph: %v", err)
	}
}
