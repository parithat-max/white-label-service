// Package user is the REST inbound adapter for the user bounded context.
// It translates HTTP requests onto the user application service.
package user

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"git.robodev.co/white-label/white-label-service/internal/application/user"
	"git.robodev.co/white-label/white-label-service/internal/domain/aggregate"
	"git.robodev.co/white-label/white-label-service/internal/domain/errcode"
	"git.robodev.co/white-label/white-label-service/pkg/httpkit"
)

// Handler adapts HTTP requests onto the user application service.
type Handler struct {
	svc *user.Service
}

func NewHandler(svc *user.Service) *Handler { return &Handler{svc: svc} }

// userResponse is the JSON shape returned to clients.
type userResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

func toUserResponse(u *aggregate.User) userResponse {
	return userResponse{
		ID:        u.ID.String(),
		Email:     u.Email.String(),
		Name:      u.Name,
		CreatedAt: u.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: u.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// listResponse wraps the page payload with metadata so clients can paginate.
type listResponse struct {
	Items      []userResponse `json:"items"`
	Page       int            `json:"page"`
	PageSize   int            `json:"pageSize"`
	Total      int64          `json:"total"`
	TotalPages int            `json:"totalPages"`
}

// List handles GET /v1/users.
func (h *Handler) List(c fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("pageSize"))

	users, total, err := h.svc.ListUsers(c.Context(), page, pageSize)
	if err != nil {
		return errEnvelope(c, fiber.StatusInternalServerError, "internal_error", err.Error())
	}

	items := make([]userResponse, 0, len(users))
	for _, u := range users {
		items = append(items, toUserResponse(u))
	}

	// Recompute the page/pageSize the service used (after clamping) so the
	// client can detect clamping. The application service owns the canonical
	// values, but here we mirror the request envelope exactly.
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
	}

	return c.JSON(httpkit.OK(listResponse{
		Items:      items,
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
	}))
}

// Get handles GET /v1/users/:id.
func (h *Handler) Get(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return errEnvelope(c, fiber.StatusBadRequest, "invalid_id", "id must be a UUID")
	}
	u, err := h.svc.GetUser(c.Context(), id)
	if err != nil {
		if errors.Is(err, errcode.ErrUserNotFound) {
			return errEnvelope(c, fiber.StatusNotFound, "user_not_found", "no user with that id")
		}
		return errEnvelope(c, fiber.StatusInternalServerError, "internal_error", err.Error())
	}
	return c.JSON(httpkit.OK(toUserResponse(u)))
}

// Routes mounts the user routes under the supplied prefix.
func (h *Handler) Routes(r fiber.Router) {
	r.Get("/users", h.List)
	r.Get("/users/:id", h.Get)
}

func errEnvelope(c fiber.Ctx, status int, code, detail string) error {
	return c.Status(status).JSON(httpkit.Err(httpStatusText(status), code, detail))
}

func httpStatusText(status int) string {
	switch status {
	case fiber.StatusBadRequest:
		return "bad request"
	case fiber.StatusNotFound:
		return "not found"
	case fiber.StatusInternalServerError:
		return "internal server error"
	default:
		return "error"
	}
}