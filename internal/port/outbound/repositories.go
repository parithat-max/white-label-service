// Package outbound declares the driven ports the application layer depends
// on. The postgres adapter (internal/adapter/outbound/postgres) implements
// these against the actual database.
package outbound

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"git.robodev.co/white-label/white-label-service/internal/domain/aggregate"
)

// UserRepository persists and loads User aggregates.
type UserRepository interface {
	// Save inserts or updates a user. Returns ErrUserEmailTaken from
	// errcode (translated by the adapter) when the email already exists on
	// a different row.
	Save(ctx context.Context, u *aggregate.User) error
	// GetByID returns errcode.ErrUserNotFound when no row matches.
	GetByID(ctx context.Context, id uuid.UUID) (*aggregate.User, error)
	// List returns up to `limit` users starting at `offset`, ordered by
	// created_at DESC. limit must be > 0.
	List(ctx context.Context, limit, offset int) ([]*aggregate.User, error)
	// Count returns the total row count — used for pagination metadata.
	Count(ctx context.Context) (int64, error)
}

// TxManager runs a function inside a single database transaction.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// NotFoundOr maps gorm.ErrRecordNotFound to the supplied domain sentinel and
// passes any other error through unchanged. Kept here so callers don't need
// to import the postgres adapter to map errors.
func NotFoundOr(err error, sentinel error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return sentinel
	}
	return err
}

// IsUniqueViolation reports whether err is a postgres unique-constraint
// violation. Repositories use it to translate DB-level errors into the
// domain sentinel ErrUserEmailTaken.
func IsUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	// gorm wraps the driver error string; the substring "duplicate key" is
	// stable across pgx / lib pq so we match on text rather than concrete
	// driver error types.
	msg := err.Error()
	return contains(msg, "duplicate key") || contains(msg, "unique constraint")
}

func contains(s, sub string) bool {
	if len(sub) == 0 {
		return true
	}
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}