// Package aggregate holds the domain aggregates. User is the aggregate root
// for the user bounded context.
package aggregate

import (
	"time"

	"github.com/google/uuid"

	"git.robodev.co/white-label/white-label-service/internal/domain/errcode"
	"git.robodev.co/white-label/white-label-service/internal/domain/valueobject"
)

// User is the aggregate root for a registered platform user.
type User struct {
	ID        uuid.UUID
	Email     valueobject.Email
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewUser constructs a fresh user aggregate. The ID is supplied by the
// caller (the application service decides whether to mint it or trust the
// transport). Timestamps come from `now` so the service controls the clock.
func NewUser(id uuid.UUID, email valueobject.Email, name string, now time.Time) (*User, error) {
	if name == "" {
		return nil, errcode.ErrInvalidUserInput
	}
	return &User{
		ID:        id,
		Email:     email,
		Name:      name,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// Rename updates the display name. Used by update flows.
func (u *User) Rename(name string, now time.Time) error {
	if name == "" {
		return errcode.ErrInvalidUserInput
	}
	u.Name = name
	u.UpdatedAt = now
	return nil
}