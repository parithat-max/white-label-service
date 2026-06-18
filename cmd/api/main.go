package main

import (
	"github.com/rs/zerolog"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"

	"git.robodev.co/white-label/white-label-service/internal/container"
	fxlog "git.robodev.co/white-label/white-label-service/internal/infrastructure/log"
)

func main() {
	fx.New(
		container.API(),
		// Only error-level fx events reach zerolog — verbose PROVIDE/INVOKE
		// traces are suppressed; startup failures stay visible.
		fx.WithLogger(func(log zerolog.Logger) fxevent.Logger {
			return &fxlog.FXLogger{Log: log}
		}),
	).Run()
}