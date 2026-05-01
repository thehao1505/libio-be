package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PageViewEvent struct {
	ID        string    `json:"id" gorm:"type:uuid;primaryKey"`
	ProfileID string    `json:"profile_id" gorm:"type:uuid;not null;index"`
	VisitorID string    `json:"visitor_id"`
	Device    string    `json:"device"`
	Country   string    `json:"country"`
	Referrer  string    `json:"referrer"`
	CreatedAt time.Time `json:"created_at"`
}

func (p *PageViewEvent) BeforeCreate(_ *gorm.DB) error {
	if p.ID == "" {
		p.ID = uuid.New().String()
	}
	return nil
}

type LinkClickEvent struct {
	ID         string    `json:"id" gorm:"type:uuid;primaryKey"`
	LinkItemID string    `json:"link_item_id" gorm:"type:uuid;not null;index"`
	ProfileID  string    `json:"profile_id" gorm:"type:uuid;not null;index"`
	VisitorID  string    `json:"visitor_id"`
	CreatedAt  time.Time `json:"created_at"`
}

func (l *LinkClickEvent) BeforeCreate(_ *gorm.DB) error {
	if l.ID == "" {
		l.ID = uuid.New().String()
	}
	return nil
}
