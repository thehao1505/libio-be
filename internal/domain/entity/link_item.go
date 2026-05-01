package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LinkItem struct {
	ID         string         `json:"id" gorm:"type:uuid;primaryKey"`
	ProfileID  string         `json:"profile_id" gorm:"type:uuid;not null;index"`
	Title      string         `json:"title" gorm:"not null"`
	URL        string         `json:"url" gorm:"not null"`
	Icon       string         `json:"icon"`
	OrderIndex int            `json:"order_index" gorm:"default:0"`
	IsActive   bool           `json:"is_active" gorm:"default:true"`
	ClickCount int64          `json:"click_count" gorm:"default:0"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
	Profile    Profile        `json:"-" gorm:"foreignKey:ProfileID"`
}

func (l *LinkItem) BeforeCreate(_ *gorm.DB) error {
	if l.ID == "" {
		l.ID = uuid.New().String()
	}
	return nil
}
