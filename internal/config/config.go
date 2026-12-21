package config

import (
	"fmt"
	"os"
	"time"

	"github.com/go-core-fx/config"
)

type http struct {
	Address     string   `koanf:"address"`
	ProxyHeader string   `koanf:"proxy_header"`
	Proxies     []string `koanf:"proxies"`

	OpenAPI openAPIConfig `koanf:"openapi"`
}

type openAPIConfig struct {
	Enabled    bool   `koanf:"enabled"`
	PublicHost string `koanf:"public_host"`
	PublicPath string `koanf:"public_path"`
}

type httpClientConfig struct {
	ProxyURL            string              `koanf:"proxy_url"`
	Bypass              string              `koanf:"bypass"`
	Timeout             time.Duration       `koanf:"timeout"`
	MaxIdleConns        int                 `koanf:"max_idle_conns"`
	MaxIdleConnsPerHost int                 `koanf:"max_idle_conns_per_host"`
	IdleConnTimeout     time.Duration       `koanf:"idle_conn_timeout"`
	TLS                 httpClientTLSConfig `koanf:"tls"`
}

type httpClientTLSConfig struct {
	RootCAFile          string `koanf:"root_ca_file"`
	RootCAPEM           string `koanf:"root_ca_pem"`
	RootCAReplaceSystem bool   `koanf:"root_ca_replace_system"`
}

type cacheConfig struct {
	URL           string        `koanf:"url"`
	SweepInterval time.Duration `koanf:"sweep_interval"`
}

type exampleConfig struct {
	Example string `koanf:"example"`
}

// omnideskConfig is the raw form of omnidesk.Config, structured like
// telegramConfig and mapped to the module-owned type by config.Module.
// Values are secrets and are never logged.
type omnideskConfig struct {
	Domain     string `koanf:"domain"`
	StaffEmail string `koanf:"staff_email"`
	APIKey     string `koanf:"api_key"`
}

// Config is the raw application configuration loaded from env and optional YAML.
type Config struct {
	HTTP       http             `koanf:"http"`
	HTTPClient httpClientConfig `koanf:"http_client"`
	Cache      cacheConfig      `koanf:"cache"`

	OmniDesk omnideskConfig `koanf:"omnidesk"`

	Example exampleConfig `koanf:"example"`
}

func Default() Config {
	return Config{
		HTTP: http{
			Address:     "127.0.0.1:3000",
			ProxyHeader: "X-Forwarded-For",
			Proxies:     []string{},
			OpenAPI: openAPIConfig{
				Enabled:    true,
				PublicHost: "",
				PublicPath: "",
			},
		},
		HTTPClient: httpClientConfig{
			ProxyURL:            "",
			Bypass:              "",
			Timeout:             0,
			MaxIdleConns:        0,
			MaxIdleConnsPerHost: 0,
			IdleConnTimeout:     0,
			TLS: httpClientTLSConfig{
				RootCAFile:          "",
				RootCAPEM:           "",
				RootCAReplaceSystem: false,
			},
		},

		Cache: cacheConfig{
			URL:           "memory://",
			SweepInterval: time.Minute,
		},

		OmniDesk: omnideskConfig{
			Domain:     "",
			StaffEmail: "",
			APIKey:     "",
		},

		Example: exampleConfig{
			Example: "example",
		},
	}
}

func New() (Config, error) {
	cfg := Default()

	options := []config.Option{}
	if yamlPath := os.Getenv("CONFIG_PATH"); yamlPath != "" {
		options = append(options, config.WithLocalYAML(yamlPath))
	}

	if err := config.Load(&cfg, options...); err != nil {
		return Config{}, fmt.Errorf("failed to load config: %w", err)
	}

	return cfg, nil
}
