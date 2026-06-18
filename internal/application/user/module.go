package user

import "go.uber.org/fx"

// Module provides the user application Service.
func Module() fx.Option {
	return fx.Module("app-user",
		fx.Provide(NewService),
	)
}