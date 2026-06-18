// Package user is the postgres adapter for the UserRepository.
package user

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"git.robodev.co/white-label/white-label-service/internal/adapter/outbound/postgres/shared"
	"git.robodev.co/white-label/white-label-service/internal/domain/aggregate"
	"git.robodev.co/white-label/white-label-service/internal/domain/errcode"
	"git.robodev.co/white-label/white-label-service/internal/port/outbound"
)

// Repository implements outbound.UserRepository over GORM.
type Repository struct {
	db *gorm.DB
}

var _ outbound.UserRepository = (*Repository)(nil)

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

// Save inserts or updates a user. Email uniqueness violations are translated
// into the domain sentinel ErrUserEmailTaken so the application layer can
// make a decision without importing gorm.
func (r *Repository) Save(ctx context.Context, u *aggregate.User) error {
	if err := shared.DBFromContext(ctx, r.db).Save(toModel(u)).Error; err != nil {
		if outbound.IsUniqueViolation(err) {
			return fmt.Errorf("%w: %s", errcode.ErrUserEmailTaken, u.Email)
		}
		return err
	}
	return nil
}

// GetByID returns errcode.ErrUserNotFound when the row is missing.
func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*aggregate.User, error) {
	var m model
	if err := shared.DBFromContext(ctx, r.db).First(&m, "id = ?", id).Error; err != nil {
		return nil, outbound.NotFoundOr(err, errcode.ErrUserNotFound)
	}
	return m.toDomain()
}

// List returns up to `limit` users starting at `offset`, ordered by
// created_at DESC. limit must be > 0 — the caller (application service)
// is responsible for clamping.
func (r *Repository) List(ctx context.Context, limit, offset int) ([]*aggregate.User, error) {
	var rows []model
	err := shared.DBFromContext(ctx, r.db).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]*aggregate.User, 0, len(rows))
	for i := range rows {
		u, err := rows[i].toDomain()
		if err != nil {
			return nil, fmt.Errorf("map row to domain: %w", err)
		}
		out = append(out, u)
	}
	return out, nil
}

// Count returns the total row count.
func (r *Repository) Count(ctx context.Context) (int64, error) {
	var n int64
	if err := shared.DBFromContext(ctx, r.db).Model(&model{}).Count(&n).Error; err != nil {
		return 0, err
	}
	return n, nil
}