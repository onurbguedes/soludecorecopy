package domain

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// ONE TO MANY WITH ORGANIZATION

type OrganizationRole struct {
	ID            uint           `gorm:"primarykey" json:"id"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"deleted_at"`
	RoleName      string         `gorm:"size:255;uniqueIndex;not null"`
	Organizations []Organization `gorm:"foreignKey:RoleID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

type OrganizationRoleRepository interface {
	Create(ctx context.Context, organizationRole *OrganizationRole) error
	Fetch(ctx context.Context) ([]OrganizationRole, error)
	GetByID(ctx context.Context, id uint) (OrganizationRole, error)
	GetByRoleName(ctx context.Context, roleName string) (OrganizationRole, error)
	Update(ctx context.Context, organizationRoleID uint, organizationRole *OrganizationRole) error
	Delete(ctx context.Context, organizationRoleID uint) error
}

type OrganizationRoleUsecase interface {
	Create(ctx context.Context, organizationRole *OrganizationRole) error
	Fetch(ctx context.Context) ([]OrganizationRole, error)
	GetByIdentifier(ctx context.Context, identifier string) (OrganizationRole, error)
	Update(ctx context.Context, organizationRoleID uint, organizationRole *OrganizationRole) error
	Delete(ctx context.Context, organizationRoleID uint) error
}
