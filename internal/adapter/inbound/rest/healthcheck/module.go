package healthcheck

import "go.uber.org/fx"

// Module provides the healthcheck REST Handler.
func Module() fx.Option {
	return fx.Module("rest-healthcheck",
		fx.Provide(NewHandler),
	)
}