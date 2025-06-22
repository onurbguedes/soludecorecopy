package domain

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// MANY TO ONE WITH USER
// MANY TO ONE WITH USERCONFIG
// MANY TO ONE WITH SERVICE

type UserServiceConfig struct {
	ID           uint           `gorm:"primarykey" json:"id"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"deleted_at"`
	UserConfigID uint           `gorm:"not null"`
	ServiceID    uint           `gorm:"not null"`
	IsFavorite   bool           `gorm:"default:false"`
	IsEnabled    bool           `gorm:"default:true"`
}

type UserServiceConfigRepository interface {
	Create(ctx context.Context, userServiceConfig *UserServiceConfig) error
	Fetch(ctx context.Context) ([]UserServiceConfig, error)
	GetByID(ctx context.Context, id uint) (UserServiceConfig, error)
	GetByUserID(ctx context.Context, userID uint) (UserServiceConfig, error)
	GetByServiceID(ctx context.Context, serviceID uint) (UserServiceConfig, error)
	Update(ctx context.Context, userServiceConfigID uint, userServiceConfig *UserServiceConfig) error
	Delete(ctx context.Context, userServiceConfigID uint) error
}

type UserServiceConfigUsecase interface {
	Create(ctx context.Context, userServiceConfig *UserServiceConfig) error
	Fetch(ctx context.Context) ([]UserServiceConfig, error)
	GetByID(ctx context.Context, id uint) (UserServiceConfig, error)
	GetByUserID(ctx context.Context, userID uint) (UserServiceConfig, error)
	GetByServiceID(ctx context.Context, serviceID uint) (UserServiceConfig, error)
	Update(ctx context.Context, userServiceConfigID uint, userServiceConfig *UserServiceConfig) error
	Delete(ctx context.Context, userServiceConfigID uint) error
}
