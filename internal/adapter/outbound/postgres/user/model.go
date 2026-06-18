package user

import (
	"time"

	"github.com/google/uuid"

	"git.robodev.co/white-label/white-label-service/internal/domain/aggregate"
	"git.robodev.co/white-label/white-label-service/internal/domain/valueobject"
)

// model is the GORM row for a User. Email is stored as plain text (unique)
// — production would either hash it or store the canonical form on a
// separate identifier column.
type model struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;column:id"`
	Email     string    `gorm:"column:email;uniqueIndex"`
	Name      string    `gorm:"column:name"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (model) TableName() string { return "users" }

func toModel(u *aggregate.User) *model {
	return &model{
		ID:        u.ID,
		Email:     u.Email.String(),
		Name:      u.Name,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

func (m *model) toDomain() (*aggregate.User, error) {
	email, err := valueobject.NewEmail(m.Email)
	if err != nil {
		return nil, err
	}
	return &aggregate.User{
		ID:        m.ID,
		Email:     email,
		Name:      m.Name,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}, nil
}