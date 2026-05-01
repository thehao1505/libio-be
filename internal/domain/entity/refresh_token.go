package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RefreshToken struct {
	ID         string     `json:"id" gorm:"type:uuid;primaryKey"`
	UserID     string     `json:"user_id" gorm:"type:uuid;not null;index"`
	TokenHash  string     `json:"-" gorm:"uniqueIndex;not null"`
	DeviceInfo string     `json:"device_info"`
	IPAddress  string     `json:"ip_address"`
	ExpiresAt  time.Time  `json:"expires_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
	CreatedAt  time.Time  `json:"created_at"`
	User       User       `json:"-" gorm:"foreignKey:UserID"`
}

func (r *RefreshToken) BeforeCreate(_ *gorm.DB) error {
	if r.ID == "" {
		r.ID = uuid.New().String()
	}
	return nil
}

func (r *RefreshToken) IsValid() bool {
	return r.RevokedAt == nil && time.Now().Before(r.ExpiresAt)
}
