package repository

import (
	"context"

	"github.com/libio/internal/domain/entity"
)

type LinkOrderUpdate struct {
	ID         string
	OrderIndex int
}

type LinkRepository interface {
	Create(ctx context.Context, link *entity.LinkItem) error
	FindByID(ctx context.Context, id string) (*entity.LinkItem, error)
	FindByProfileID(ctx context.Context, profileID string) ([]*entity.LinkItem, error)
	CountByProfileID(ctx context.Context, profileID string) (int64, error)
	Update(ctx context.Context, link *entity.LinkItem) error
	SoftDelete(ctx context.Context, id string) error
	BulkUpdateOrder(ctx context.Context, updates []LinkOrderUpdate) error
}
