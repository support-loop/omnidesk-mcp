package mcpserver_test

import (
	"net/http"
	"testing"

	"github.com/go-core-fx/healthfx"
	"github.com/support-loop/omnidesk-mcp/internal/mcpserver"
	"github.com/support-loop/omnidesk-mcp/internal/omnidesk"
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
		fx.Supply(omnidesk.Config{
			Domain:     "https://example.invalid",
			StaffEmail: "staff@example.com",
			APIKey:     "test-key",
		}),
		fx.Provide(func() *http.Client { return http.DefaultClient }),
		omnidesk.Module(),
		mcpserver.Module(),
		fx.Invoke(func(*mcpserver.Server) {}),
	)
	if err := app.Err(); err != nil {
		t.Fatalf("fx graph: %v", err)
	}
}
