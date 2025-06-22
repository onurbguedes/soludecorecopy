package domain

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// ONE TO MANY WITH USER
// Admin, Manager, User, Guest

type UserRole struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`
	RoleName  string         `gorm:"size:255;uniqueIndex;not null"`
	Users     []User         `gorm:"foreignKey:RoleID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

type UserRoleRepository interface {
	Create(ctx context.Context, userRole *UserRole) error
	Fetch(ctx context.Context) ([]UserRole, error)
	GetByID(ctx context.Context, id uint) (UserRole, error)
	GetByRoleName(ctx context.Context, roleName string) (UserRole, error)
	Update(ctx context.Context, userRoleID uint, userRole *UserRole) error
	Delete(ctx context.Context, userRoleID uint) error
}

type UserRoleUsecase interface {
	Create(ctx context.Context, userRole *UserRole) error
	Fetch(ctx context.Context) ([]UserRole, error)
	GetByIdentifier(ctx context.Context, identifier string) (UserRole, error)
	Update(ctx context.Context, userRoleID uint, userRole *UserRole) error
	Delete(ctx context.Context, userRoleID uint) error
}
