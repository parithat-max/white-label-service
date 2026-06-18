package config

// LogConfig drives the zerolog provider. Fields resolve to LOG_LEVEL and
// LOG_FORMAT in the env.
type LogConfig struct {
	Level  string `env:"LEVEL" envDefault:"info"`  // debug, info, warn, error
	Format string `env:"FORMAT" envDefault:"json"` // "json" (production) or "console" (dev)
}