package domain

import (
	"time"

	"gorm.io/gorm"
)

// ONE TO ONE WITH USER

type UserConfig struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`
	UserID    uint           `gorm:"not null;uniqueIndex"`
	Theme     string         `gorm:"size:255"`
	Language  string         `gorm:"size:255"`
}

type UserConfigRepository interface {
	Create(userConfig *UserConfig) error
	Fetch() ([]UserConfig, error)
	GetByID(id uint) (UserConfig, error)
	GetByUserID(userID uint) (UserConfig, error)
	Update(userConfigID uint, userConfig *UserConfig) error
	Delete(userConfigID uint) error
}

type UserConfigUsecase interface {
	Create(userConfig *UserConfig) error
	Fetch() ([]UserConfig, error)
	GetByID(id uint) (UserConfig, error)
	GetByUserID(userID uint) (UserConfig, error)
	Update(userConfigID uint, userConfig *UserConfig) error
	Delete(userConfigID uint) error
}
