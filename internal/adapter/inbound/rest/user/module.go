package user

import "go.uber.org/fx"

// Module provides the user REST Handler.
func Module() fx.Option {
	return fx.Module("rest-user",
		fx.Provide(NewHandler),
	)
}