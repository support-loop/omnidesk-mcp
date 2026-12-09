package config

import (
	"github.com/go-core-fx/cachefx"
	"github.com/go-core-fx/fiberfx"
	"github.com/go-core-fx/fiberfx/openapi"
	"github.com/go-core-fx/httpfx"
	"github.com/support-loop/omnidesk-mcp/internal/example"
	"github.com/support-loop/omnidesk-mcp/internal/omnidesk"
	"go.uber.org/fx"
)

func Module() fx.Option {
	return fx.Module(
		"config",
		fx.Provide(New, fx.Private),
		fx.Provide(
			func(cfg Config) fiberfx.Config {
				return fiberfx.Config{
					Address:     cfg.HTTP.Address,
					ProxyHeader: cfg.HTTP.ProxyHeader,
					Proxies:     cfg.HTTP.Proxies,
				}
			},
			func(cfg Config) openapi.Config {
				return openapi.Config{
					Enabled:    cfg.HTTP.OpenAPI.Enabled,
					PublicHost: cfg.HTTP.OpenAPI.PublicHost,
					PublicPath: cfg.HTTP.OpenAPI.PublicPath,
				}
			},
			func(cfg Config) httpfx.Config {
				return httpfx.Config{
					ProxyURL:            cfg.HTTPClient.ProxyURL,
					Bypass:              cfg.HTTPClient.Bypass,
					Timeout:             cfg.HTTPClient.Timeout,
					MaxIdleConns:        cfg.HTTPClient.MaxIdleConns,
					MaxIdleConnsPerHost: cfg.HTTPClient.MaxIdleConnsPerHost,
					IdleConnTimeout:     cfg.HTTPClient.IdleConnTimeout,
					TLS: httpfx.TLSConfig{
						RootCAFile:          cfg.HTTPClient.TLS.RootCAFile,
						RootCAPEM:           cfg.HTTPClient.TLS.RootCAPEM,
						RootCAReplaceSystem: cfg.HTTPClient.TLS.RootCAReplaceSystem,
					},
				}
			},
			func(cfg Config) cachefx.Config {
				return cachefx.Config{
					URL:           cfg.Cache.URL,
					SweepInterval: cfg.Cache.SweepInterval,
				}
			},
		),
		fx.Provide(func(cfg Config) example.Config {
			return example.Config{
				Example: cfg.Example.Example,
			}
		}),
		fx.Provide(func(cfg Config) omnidesk.Config {
			return omnidesk.Config{
				Domain:     cfg.OmniDesk.Domain,
				StaffEmail: cfg.OmniDesk.StaffEmail,
				APIKey:     cfg.OmniDesk.APIKey,
			}
		}),
	)
}
