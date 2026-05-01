package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Profile struct {
	ID                string         `json:"id" gorm:"type:uuid;primaryKey"`
	UserID            string         `json:"user_id" gorm:"type:uuid;uniqueIndex;not null"`
	Username          string         `json:"username" gorm:"uniqueIndex;not null"`
	DisplayName       string         `json:"display_name"`
	Bio               string         `json:"bio"`
	AvatarURL         string         `json:"avatar_url"`
	ThemeConfig       string         `json:"theme_config" gorm:"type:jsonb;default:'{}'"`
	IsPublic          bool           `json:"is_public" gorm:"default:true"`
	UsernameChangedAt *time.Time     `json:"username_changed_at"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `json:"-" gorm:"index"`
	User              User           `json:"-" gorm:"foreignKey:UserID"`
}

func (p *Profile) BeforeCreate(_ *gorm.DB) error {
	if p.ID == "" {
		p.ID = uuid.New().String()
	}
	return nil
}
