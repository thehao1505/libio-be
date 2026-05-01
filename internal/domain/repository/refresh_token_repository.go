package repository

import (
	"context"

	"github.com/libio/internal/domain/entity"
)

type RefreshTokenRepository interface {
	Create(ctx context.Context, token *entity.RefreshToken) error
	FindByTokenHash(ctx context.Context, hash string) (*entity.RefreshToken, error)
	FindByID(ctx context.Context, id string) (*entity.RefreshToken, error)
	ListActiveByUserID(ctx context.Context, userID string) ([]*entity.RefreshToken, error)
	RevokeByID(ctx context.Context, id string) error
	RevokeAllByUserID(ctx context.Context, userID string) error
}
