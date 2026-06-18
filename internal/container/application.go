package container

import (
	"go.uber.org/fx"

	"git.robodev.co/white-label/white-label-service/internal/application/user"
)

// Application composes the bounded-context application services.
func Application() fx.Option {
	return fx.Options(
		user.Module(), // *user.Service
	)
}