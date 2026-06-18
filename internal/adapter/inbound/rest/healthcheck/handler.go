package healthcheck

import (
	"github.com/gofiber/fiber/v3"

	"git.robodev.co/white-label/white-label-service/pkg/httpkit"
)

// Handler exposes liveness/readiness probes. Endpoints are unversioned by
// intent — probes don't speak versioned APIs.
type Handler struct{}

func NewHandler() *Handler { return &Handler{} }

// Check is the liveness probe.
func (h *Handler) Check(c fiber.Ctx) error {
	return c.JSON(httpkit.OK(fiber.Map{"status": "ok"}))
}

// Ready is the readiness probe.
func (h *Handler) Ready(c fiber.Ctx) error {
	return c.JSON(httpkit.OK(fiber.Map{"status": "ready"}))
}

// Routes mounts the probe endpoints. Caller controls the prefix.
func (h *Handler) Routes(r fiber.Router) {
	r.Get("/healthcheck/v1/check", h.Check)
	r.Get("/healthcheck/v1/ready", h.Ready)
}