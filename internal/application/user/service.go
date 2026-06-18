// Package user implements the user use cases (list + fetch today; create /
// update / delete will land here as the bounded context grows).
package user

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"git.robodev.co/white-label/white-label-service/internal/domain/aggregate"
	"git.robodev.co/white-label/white-label-service/internal/domain/errcode"
	"git.robodev.co/white-label/white-label-service/internal/domain/valueobject"
	"git.robodev.co/white-label/white-label-service/internal/port/outbound"
)

// defaultPageSize is the page size used when callers don't ask for one.
const defaultPageSize = 20

// maxPageSize caps how many rows a single List call may return — defends
// the DB and the JSON envelope from runaway queries.
const maxPageSize = 100

// Service orchestrates the User use cases over the outbound repository.
type Service struct {
	users  outbound.UserRepository
	logger zerolog.Logger
	now    func() time.Time
}

// ServiceParams declares fx dependencies.
type ServiceParams struct {
	fx.In

	Users  outbound.UserRepository
	Logger zerolog.Logger
}

// NewService constructs the user application service.
func NewService(p ServiceParams) *Service {
	return &Service{
		users:  p.Users,
		logger: p.Logger.With().Str("component", "user-service").Logger(),
		now:    time.Now,
	}
}

// ListUsers returns a page of users plus the total row count so the
// inbound layer can build a pagination envelope. `page` is 1-indexed;
// `pageSize <= 0` falls back to defaultPageSize.
func (s *Service) ListUsers(ctx context.Context, page, pageSize int) ([]*aggregate.User, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = defaultPageSize
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}

	total, err := s.users.Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}

	offset := (page - 1) * pageSize
	users, err := s.users.List(ctx, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}
	return users, total, nil
}

// GetUser returns the aggregate by id, or errcode.ErrUserNotFound.
func (s *Service) GetUser(ctx context.Context, id uuid.UUID) (*aggregate.User, error) {
	return s.users.GetByID(ctx, id)
}

// CreateUser is the write side of the bounded context — included so the
// inbound handler can ship POST /v1/users once the team is ready. The
// repository translates unique-constraint failures into ErrUserEmailTaken.
func (s *Service) CreateUser(ctx context.Context, emailRaw, name string) (*aggregate.User, error) {
	email, err := valueobject.NewEmail(emailRaw)
	if err != nil {
		return nil, fmt.Errorf("%w: email", errcode.ErrInvalidUserInput)
	}
	u, err := aggregate.NewUser(uuid.New(), email, name, s.now())
	if err != nil {
		return nil, err
	}
	if err := s.users.Save(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}