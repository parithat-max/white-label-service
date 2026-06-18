package rest

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

// RegisterGlobalMiddleware applies cross-cutting middleware. Currently
// request-id and panic recovery. Auth, CORS, and OTEL land here as they ship.
func RegisterGlobalMiddleware(app *fiber.App) {
	app.Use(requestid.New())
	app.Use(recover.New())
}