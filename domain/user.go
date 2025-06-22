package domain

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// MANY TO ONE WITH ORGANIZATION

type User struct {
	ID             uint             `gorm:"primarykey" json:"id"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`
	DeletedAt      gorm.DeletedAt   `gorm:"index" json:"deleted_at"`
	Email          string           `gorm:"size:255;uniqueIndex;not null"`
	Password       string           `gorm:"size:255;not null"`
	OrganizationID uint             `gorm:"not nul;Index"`
	Organization   Organization     `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"` // Relationship to Organization
	RoleID         uint             `gorm:"not null;Index"`
	Role           UserRole         `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"` // Relationship to UserRole
	Bio            UserBio          `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Metrics        UserMetrics      `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Configs        UserConfig       `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Logs           []UserLog        `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	ServiceLogs    []UserServiceLog `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

type CreateUser struct {
	FirstName        string `json:"first_name" binding:"required"`
	LastName         string `json:"last_name" binding:"required"`
	Email            string `json:"email" binding:"required,email"`
	Password         string `json:"password" binding:"required,min=8"`
	OrganizationCode string `json:"organization_code" binding:"required"`
	RoleID           uint   `json:"role_id"`
}

type UpdateUserRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type PublicUser struct {
	ID               uint   `json:"id"`
	Email            string `json:"email"`
	FirstName        string `json:"first_name"`
	OrganizationID   uint   `json:"organization_id"`
	OrganizationName string `json:"organization_name"`
	RoleID           uint   `json:"role_id"`
}

type UserStatistic struct {
	Name          string    `json:"name"`
	LastAccess    time.Time `json:"last_access"`
	AccessCount30 int64     `json:"access_count_30"`
}

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	Fetch(ctx context.Context) ([]User, error)
	GetByID(ctx context.Context, id uint) (User, error)
	GetByEmail(ctx context.Context, email string) (User, error)
	Update(ctx context.Context, userID uint, user *User) error
	Archive(ctx context.Context, userID uint) error
}

type UserUsecase interface {
	Create(ctx context.Context, user *CreateUser) error
	Fetch(ctx context.Context) ([]PublicUser, error)
	GetByIdentifier(ctx context.Context, identifier string) (PublicUser, error)
	Update(ctx context.Context, authenticatedUserID, targetUserID uint, req *UpdateUserRequest) error
	Archive(ctx context.Context, userID uint) error
}

// EXEMPLE TIP: To access Bio from a User, use the following:

// var user domain.User
// err := db.Preload("Bio").First(&user, 1).Error
// if err != nil {
// 	return err
// }
