package container

import (
	"go.uber.org/fx"

	"git.robodev.co/white-label/white-label-service/internal/adapter/inbound/rest"
	"git.robodev.co/white-label/white-label-service/internal/adapter/inbound/rest/healthcheck"
	"git.robodev.co/white-label/white-label-service/internal/adapter/inbound/rest/user"
	"git.robodev.co/white-label/white-label-service/internal/infrastructure/fiber"
)

// InboundAdapter composes the cmd/api HTTP surface.
func InboundAdapter() fx.Option {
	return fx.Options(
		fiber.Module(),       // *fiber.App + lifecycle
		healthcheck.Module(), // *healthcheck.Handler
		user.Module(),        // *user.Handler
		rest.Module(),        // RegisterRoutes invoke
	)
}