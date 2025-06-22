package domain

import (
	"context"
	"time"

	"gorm.io/gorm"
)

type Organization struct {
	ID                 uint                     `gorm:"primarykey" json:"id"`
	CreatedAt          time.Time                `json:"created_at"`
	UpdatedAt          time.Time                `json:"updated_at"`
	DeletedAt          gorm.DeletedAt           `gorm:"index" json:"deleted_at"`
	Name               string                   `gorm:"size:255;uniqueIndex;not null"`
	Nickname           string                   `gorm:"size:255"`
	LogoUrl            string                   `gorm:"size:255"`
	RoleID             uint                     `gorm:"not null"`
	Role               OrganizationRole         `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Users              []User                   `gorm:"foreignKey:OrganizationID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Subscription       OrganizationSubscription `gorm:"foreignKey:OrganizationID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	SubscribedServices []Service                `gorm:"many2many:organization_services;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Metrics            OrganizationMetrics      `gorm:"foreignKey:OrganizationID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	// Unique 8-character code for organization identification
	Code string `gorm:"size:8;uniqueIndex;not null" json:"code"`
}

type CreateOrganization struct {
	Name               string `json:"name" binding:"required"`
	OrganizationRoleID uint   `json:"organization_role_id" binding:"required,number"`
	// Code is generated automatically, not required in request
}

type PublicOrganization struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	Nickname string `json:"nickname"`
	LogoUrl  string `json:"logo_url"`
	Code     string `json:"code"`
}

type OrganizationRepository interface {
	Create(ctx context.Context, organization *Organization) error
	Fetch(ctx context.Context) ([]Organization, error)
	GetByID(ctx context.Context, id uint) (Organization, error)
	GetByName(ctx context.Context, name string) (Organization, error)
	GetByCode(ctx context.Context, code string) (Organization, error)
	GetUsers(ctx context.Context, id, limit, offset uint) ([]User, error)
	GetSubscribedServices(ctx context.Context, id uint) ([]PublicService, error)
	Update(ctx context.Context, organizationID uint, organization *Organization) error
	Delete(ctx context.Context, organizationID uint) error
}

type OrganizationUsecase interface {
	Create(ctx context.Context, organization *Organization) error
	Fetch(ctx context.Context) ([]PublicOrganization, error)
	GetByIdentifier(ctx context.Context, identifier string) (PublicOrganization, error)
	GetUsers(ctx context.Context, id, limit, offset uint) ([]PublicUser, error)
	GetUserStatistics(ctx context.Context, organizationID uint) ([]UserStatistic, error)
	GetSubscribedServices(ctx context.Context, id uint) ([]PublicService, error)
	GetServiceCategories(ctx context.Context, organizationID uint) ([]string, error)
	Update(ctx context.Context, organizationID uint, organization *Organization) error
	Delete(ctx context.Context, organizationID uint) error
	ResetCode(ctx context.Context, organizationID uint) (string, error)
}
