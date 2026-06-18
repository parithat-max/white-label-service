package container

import (
	"go.uber.org/fx"

	"git.robodev.co/white-label/white-label-service/internal/adapter/inbound/rest"
	"git.robodev.co/white-label/white-label-service/internal/adapter/inbound/rest/healthcheck"
	"git.robodev.co/white-label/white-label-service/internal/infrastructure/fiber"
)

// InboundAdapter composes the cmd/api HTTP surface. Today this is just the
// healthcheck handler — additional REST handlers will be wired in here as
// new bounded contexts land.
func InboundAdapter() fx.Option {
	return fx.Options(
		fiber.Module(),       // *fiber.App + lifecycle
		healthcheck.Module(), // *healthcheck.Handler
		rest.Module(),        // RegisterRoutes invoke
	)
}