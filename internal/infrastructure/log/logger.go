package log

import (
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"git.robodev.co/white-label/white-label-service/internal/config"
)

// Provide constructs the service-wide zerolog.Logger from narrow config
// slices (LogConfig for level/format, AppConfig for the env label).
func Provide(logCfg *config.LogConfig, appCfg *config.AppConfig) zerolog.Logger {
	level, err := zerolog.ParseLevel(logCfg.Level)
	if err != nil {
		level = zerolog.InfoLevel
	}

	var w io.Writer = os.Stdout
	if logCfg.Format == "console" {
		w = zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}
	}

	return zerolog.New(w).
		Level(level).
		With().
		Timestamp().
		Str("service", "white-label-service").
		Str("env", appCfg.Env).
		Logger()
}

func Module() fx.Option {
	return fx.Module("infra-log",
		fx.Provide(Provide),
	)
}