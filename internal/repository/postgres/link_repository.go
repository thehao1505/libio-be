package postgres

import (
	"context"
	"errors"

	"github.com/libio/internal/domain/entity"
	"github.com/libio/internal/domain/repository"
	"gorm.io/gorm"
)

type linkRepo struct {
	db *gorm.DB
}

func NewLinkRepository(db *gorm.DB) repository.LinkRepository {
	return &linkRepo{db: db}
}

func (r *linkRepo) Create(ctx context.Context, link *entity.LinkItem) error {
	return r.db.WithContext(ctx).Create(link).Error
}

func (r *linkRepo) FindByID(ctx context.Context, id string) (*entity.LinkItem, error) {
	var link entity.LinkItem
	if err := r.db.WithContext(ctx).First(&link, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &link, nil
}

func (r *linkRepo) FindByProfileID(ctx context.Context, profileID string) ([]*entity.LinkItem, error) {
	var links []*entity.LinkItem
	err := r.db.WithContext(ctx).
		Where("profile_id = ?", profileID).
		Order("order_index ASC").
		Find(&links).Error
	return links, err
}

func (r *linkRepo) CountByProfileID(ctx context.Context, profileID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.LinkItem{}).
		Where("profile_id = ?", profileID).
		Count(&count).Error
	return count, err
}

func (r *linkRepo) Update(ctx context.Context, link *entity.LinkItem) error {
	return r.db.WithContext(ctx).Save(link).Error
}

func (r *linkRepo) SoftDelete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&entity.LinkItem{}, "id = ?", id).Error
}

func (r *linkRepo) BulkUpdateOrder(ctx context.Context, updates []repository.LinkOrderUpdate) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, u := range updates {
			if err := tx.Model(&entity.LinkItem{}).
				Where("id = ?", u.ID).
				Update("order_index", u.OrderIndex).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
