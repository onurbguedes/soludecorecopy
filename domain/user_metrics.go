package domain

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// ONE TO ONE WITH USER

type UserMetrics struct {
	ID                 uint           `gorm:"primarykey" json:"id"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"deleted_at"`
	UserID             uint           `gorm:"not null;uniqueIndex"`
	FavoriteServiceID  uint           `gorm:""`
	LastIP             string         `gorm:"size:255"`
	LastLogin          string         `gorm:"size:255"`
	TotalLogins        int
	TotalUsageDuration int
}

type UserMetricsRepository interface {
	Create(ctx context.Context, userMetrics *UserMetrics) error
	Fetch(ctx context.Context) ([]UserMetrics, error)
	GetByID(ctx context.Context, id uint) (UserMetrics, error)
	GetByUserID(ctx context.Context, userID uint) (UserMetrics, error)
	Update(ctx context.Context, userMetricsID uint, userMetrics *UserMetrics) error
	Delete(ctx context.Context, userMetricsID uint) error
}

type UserMetricsUsecase interface {
	Create(ctx context.Context, userMetrics *UserMetrics) error
	Fetch(ctx context.Context) ([]UserMetrics, error)
	GetByID(ctx context.Context, id uint) (UserMetrics, error)
	GetByUserID(ctx context.Context, userID uint) (UserMetrics, error)
	Update(ctx context.Context, userMetricsID uint, userMetrics *UserMetrics) error
	Delete(ctx context.Context, userMetricsID uint) error
}
