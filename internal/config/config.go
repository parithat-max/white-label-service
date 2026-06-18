package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
	"go.uber.org/fx"
)

// Config is the root configuration for the white-label-service. Per-concern
// sub-configs live in sibling files; envPrefix scopes each one's env vars.
type Config struct {
	App    AppConfig    // APP_ENV, HTTP_SERVER_PORT (no namespace)
	Log    LogConfig    `envPrefix:"LOG_"`
	Health HealthConfig // HEALTH_LISTEN_ADDR
}

// Load reads the entire Config from environment variables.
func Load() (*Config, error) {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return nil, fmt.Errorf("parse env: %w", err)
	}
	return &cfg, nil
}

// Module provides the root *Config plus narrow projections.
func Module() fx.Option {
	return fx.Module("config",
		fx.Provide(
			Load,
			func(c *Config) *AppConfig { return &c.App },
			func(c *Config) *LogConfig { return &c.Log },
			func(c *Config) *HealthConfig { return &c.Health },
		),
	)
}