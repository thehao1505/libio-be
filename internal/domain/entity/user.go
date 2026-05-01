package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	UserRoleUser  = "user"
	UserRoleAdmin = "admin"

	UserPlanFree = "free"
	UserPlanPro  = "pro"

	UserStatusActive    = "active"
	UserStatusSuspended = "suspended"
	UserStatusDeleted   = "deleted"
)

type User struct {
	ID                  string         `json:"id" gorm:"type:uuid;primaryKey"`
	Email               string         `json:"email" gorm:"uniqueIndex;not null"`
	PasswordHash        string         `json:"-" gorm:"not null"`
	Role                string         `json:"role" gorm:"default:user"`
	Plan                string         `json:"plan" gorm:"default:free"`
	Status              string         `json:"status" gorm:"default:active"`
	IsVerified          bool           `json:"is_verified" gorm:"default:false"`
	VerifyToken         string         `json:"-"`
	VerifyTokenExpiry   *time.Time     `json:"-"`
	ResetToken          string         `json:"-"`
	ResetTokenExpiry    *time.Time     `json:"-"`
	FailedLoginAttempts int            `json:"-" gorm:"default:0"`
	LockedUntil         *time.Time     `json:"-"`
	CreatedAt           time.Time      `json:"created_at"`
	UpdatedAt           time.Time      `json:"updated_at"`
	DeletedAt           gorm.DeletedAt `json:"-" gorm:"index"`
}

func (u *User) BeforeCreate(_ *gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.New().String()
	}
	return nil
}
