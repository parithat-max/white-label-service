package fiber

import (
	"context"
	"fmt"

	gofiber "github.com/gofiber/fiber/v3"
	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"git.robodev.co/white-label/white-label-service/internal/config"
)

// NewApp constructs the Fiber app. Routes are attached by the inbound REST
// adapter; this constructor only returns the instance.
func NewApp() *gofiber.App {
	return gofiber.New(gofiber.Config{AppName: "white-label-service"})
}

// LifecycleParams binds Fiber start/stop into the fx lifecycle.
type LifecycleParams struct {
	fx.In
	Lifecycle fx.Lifecycle
	App       *gofiber.App
	Config    *config.AppConfig
	Logger    zerolog.Logger
}

// RegisterServerLifecycle wires Fiber listen/shutdown into fx hooks. Listen
// runs inside OnStart, which fires after every fx.Invoke (including route
// registration) so routes are attached before traffic is accepted.
func RegisterServerLifecycle(p LifecycleParams) {
	addr := fmt.Sprintf(":%d", p.Config.Port)
	p.Lifecycle.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			go func() {
				p.Logger.Info().Str("addr", addr).Msg("http server starting")
				if err := p.App.Listen(addr, gofiber.ListenConfig{DisableStartupMessage: true}); err != nil {
					p.Logger.Error().Err(err).Msg("http listen error")
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			p.Logger.Info().Msg("http server stopping")
			return p.App.ShutdownWithContext(ctx)
		},
	})
}

// Module provides the *fiber.App and binds listen/shutdown.
func Module() fx.Option {
	return fx.Module("infra-fiber",
		fx.Provide(NewApp),
		fx.Invoke(RegisterServerLifecycle),
	)
}