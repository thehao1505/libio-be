package link

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/libio/internal/domain/apperror"
	"github.com/libio/internal/domain/entity"
	"github.com/libio/internal/domain/repository"
	"github.com/libio/internal/infrastructure/config"
)

type Usecase struct {
	linkRepo    repository.LinkRepository
	profileRepo repository.ProfileRepository
	cfg         *config.Config
}

func NewUsecase(
	linkRepo repository.LinkRepository,
	profileRepo repository.ProfileRepository,
	cfg *config.Config,
) *Usecase {
	return &Usecase{linkRepo: linkRepo, profileRepo: profileRepo, cfg: cfg}
}

func (u *Usecase) GetLinks(ctx context.Context, userID string) ([]*entity.LinkItem, error) {
	profile, err := u.profileRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, apperror.ErrNotFound
	}
	return u.linkRepo.FindByProfileID(ctx, profile.ID)
}

func (u *Usecase) CreateLink(ctx context.Context, userID string, in CreateLinkInput) (*entity.LinkItem, error) {
	if err := validateURL(in.URL); err != nil {
		return nil, err
	}

	profile, err := u.profileRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, apperror.ErrNotFound
	}

	// Enforce free plan limit (Pro plan support can be added by checking user.Plan)
	count, err := u.linkRepo.CountByProfileID(ctx, profile.ID)
	if err != nil {
		return nil, err
	}
	if count >= int64(u.cfg.App.FreeLinkLimit) {
		return nil, apperror.ErrLinkLimitExceeded
	}

	link := &entity.LinkItem{
		ProfileID:  profile.ID,
		Title:      in.Title,
		URL:        in.URL,
		Icon:       in.Icon,
		OrderIndex: int(count),
		IsActive:   true,
	}
	if err := u.linkRepo.Create(ctx, link); err != nil {
		return nil, err
	}
	return link, nil
}

func (u *Usecase) UpdateLink(ctx context.Context, userID, linkID string, in UpdateLinkInput) (*entity.LinkItem, error) {
	link, err := u.ownerLink(ctx, userID, linkID)
	if err != nil {
		return nil, err
	}

	if in.Title != nil {
		link.Title = *in.Title
	}
	if in.URL != nil {
		if err := validateURL(*in.URL); err != nil {
			return nil, err
		}
		link.URL = *in.URL
	}
	if in.Icon != nil {
		link.Icon = *in.Icon
	}
	if in.IsActive != nil {
		link.IsActive = *in.IsActive
	}

	if err := u.linkRepo.Update(ctx, link); err != nil {
		return nil, err
	}
	return link, nil
}

func (u *Usecase) DeleteLink(ctx context.Context, userID, linkID string) error {
	if _, err := u.ownerLink(ctx, userID, linkID); err != nil {
		return err
	}
	return u.linkRepo.SoftDelete(ctx, linkID)
}

func (u *Usecase) ToggleLink(ctx context.Context, userID, linkID string) (*entity.LinkItem, error) {
	link, err := u.ownerLink(ctx, userID, linkID)
	if err != nil {
		return nil, err
	}
	link.IsActive = !link.IsActive
	if err := u.linkRepo.Update(ctx, link); err != nil {
		return nil, err
	}
	return link, nil
}

func (u *Usecase) ReorderLinks(ctx context.Context, userID string, in ReorderLinksInput) error {
	profile, err := u.profileRepo.FindByUserID(ctx, userID)
	if err != nil {
		return err
	}
	if profile == nil {
		return apperror.ErrNotFound
	}

	updates := make([]repository.LinkOrderUpdate, len(in.Links))
	for i, item := range in.Links {
		updates[i] = repository.LinkOrderUpdate{ID: item.ID, OrderIndex: item.OrderIndex}
	}
	return u.linkRepo.BulkUpdateOrder(ctx, updates)
}

// ownerLink fetches a link and verifies it belongs to the given user.
func (u *Usecase) ownerLink(ctx context.Context, userID, linkID string) (*entity.LinkItem, error) {
	profile, err := u.profileRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, apperror.ErrNotFound
	}
	link, err := u.linkRepo.FindByID(ctx, linkID)
	if err != nil {
		return nil, err
	}
	if link == nil || link.ProfileID != profile.ID {
		return nil, apperror.ErrNotFound
	}
	return link, nil
}

func validateURL(rawURL string) error {
	if !strings.HasPrefix(rawURL, "https://") {
		return fmt.Errorf("URL must start with https://")
	}
	if _, err := url.ParseRequestURI(rawURL); err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}
	return nil
}
