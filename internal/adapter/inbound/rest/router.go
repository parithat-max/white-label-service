package rest

import (
	"github.com/gofiber/fiber/v3"
	"go.uber.org/fx"

	"git.robodev.co/white-label/white-label-service/internal/adapter/inbound/rest/healthcheck"
	"git.robodev.co/white-label/white-label-service/internal/adapter/inbound/rest/user"
)

// RouterParams gathers every resource handler that registers routes.
type RouterParams struct {
	fx.In

	App         *fiber.App
	Healthcheck *healthcheck.Handler
	User        *user.Handler
}

// RegisterRoutes wires every handler onto the Fiber app. Called from
// rest.Module via fx.Invoke after middleware is installed.
func RegisterRoutes(p RouterParams) {
	RegisterGlobalMiddleware(p.App)

	p.Healthcheck.Routes(p.App)

	v1 := p.App.Group("/v1")
	p.User.Routes(v1)
}