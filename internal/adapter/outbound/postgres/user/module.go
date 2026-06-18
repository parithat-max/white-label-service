package user

import (
	"go.uber.org/fx"

	"git.robodev.co/white-label/white-label-service/internal/port/outbound"
)

// Module provides the postgres Repository bound to UserRepository.
func Module() fx.Option {
	return fx.Module("postgres-user",
		fx.Provide(
			fx.Annotate(NewRepository, fx.As(new(outbound.UserRepository))),
		),
	)
}