package repository

import (
	"context"

	"github.com/libio/internal/domain/entity"
)

type ProfileRepository interface {
	Create(ctx context.Context, profile *entity.Profile) error
	FindByUserID(ctx context.Context, userID string) (*entity.Profile, error)
	FindByUsername(ctx context.Context, username string) (*entity.Profile, error)
	Update(ctx context.Context, profile *entity.Profile) error
	IsUsernameTaken(ctx context.Context, username string, excludeUserID string) (bool, error)
}
