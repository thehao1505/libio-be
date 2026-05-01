package user

import (
	"bytes"
	"context"
	"fmt"
	"regexp"
	"time"
	"unicode"

	"github.com/libio/internal/domain/apperror"
	"github.com/libio/internal/domain/entity"
	"github.com/libio/internal/domain/repository"
	"github.com/libio/internal/infrastructure/storage"
	"golang.org/x/crypto/bcrypt"
)

const usernameChangeCooldown = 30 * 24 * time.Hour

var validUsername = regexp.MustCompile(`^[a-z0-9_\-]{3,30}$`)

type Usecase struct {
	profileRepo repository.ProfileRepository
	userRepo    repository.UserRepository
	storage     storage.Storage
}

func NewUsecase(
	profileRepo repository.ProfileRepository,
	userRepo repository.UserRepository,
	stor storage.Storage,
) *Usecase {
	return &Usecase{
		profileRepo: profileRepo,
		userRepo:    userRepo,
		storage:     stor,
	}
}

func (u *Usecase) GetProfile(ctx context.Context, userID string) (*entity.Profile, error) {
	return u.profileRepo.FindByUserID(ctx, userID)
}

func (u *Usecase) UpdateProfile(ctx context.Context, userID string, in UpdateProfileInput) (*entity.Profile, error) {
	profile, err := u.profileRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, apperror.ErrNotFound
	}

	if in.Username != "" && in.Username != profile.Username {
		if !validUsername.MatchString(in.Username) {
			return nil, fmt.Errorf("username must contain only lowercase letters, digits, underscores or hyphens")
		}
		if profile.UsernameChangedAt != nil && time.Since(*profile.UsernameChangedAt) < usernameChangeCooldown {
			return nil, apperror.ErrUsernameChangeCooldown
		}
		taken, err := u.profileRepo.IsUsernameTaken(ctx, in.Username, userID)
		if err != nil {
			return nil, err
		}
		if taken {
			return nil, apperror.ErrUsernameAlreadyTaken
		}
		profile.Username = in.Username
		now := time.Now()
		profile.UsernameChangedAt = &now
	}

	if in.DisplayName != "" {
		profile.DisplayName = in.DisplayName
	}
	if in.Bio != "" {
		profile.Bio = in.Bio
	}
	if in.IsPublic != nil {
		profile.IsPublic = *in.IsPublic
	}

	if err := u.profileRepo.Update(ctx, profile); err != nil {
		return nil, err
	}
	return profile, nil
}

func (u *Usecase) UpdateAvatar(ctx context.Context, userID string, data []byte, contentType string) (*entity.Profile, error) {
	profile, err := u.profileRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, apperror.ErrNotFound
	}

	key := fmt.Sprintf("avatars/%s", userID)
	url, err := u.storage.Upload(ctx, key, bytes.NewReader(data), contentType)
	if err != nil {
		return nil, err
	}
	profile.AvatarURL = url
	if err := u.profileRepo.Update(ctx, profile); err != nil {
		return nil, err
	}
	return profile, nil
}

func (u *Usecase) CheckUsernameAvailable(ctx context.Context, username, excludeUserID string) (bool, error) {
	if !validUsername.MatchString(username) {
		return false, nil
	}
	taken, err := u.profileRepo.IsUsernameTaken(ctx, username, excludeUserID)
	return !taken, err
}

func (u *Usecase) ChangePassword(ctx context.Context, userID string, in ChangePasswordInput) error {
	user, err := u.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return apperror.ErrNotFound
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.CurrentPassword)); err != nil {
		return apperror.ErrInvalidCredentials
	}
	if err := validateNewPassword(in.NewPassword); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.PasswordHash = string(hash)
	return u.userRepo.Update(ctx, user)
}

func (u *Usecase) DeleteAccount(ctx context.Context, userID string, in DeleteAccountInput) error {
	user, err := u.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return apperror.ErrNotFound
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)); err != nil {
		return apperror.ErrInvalidCredentials
	}
	return u.userRepo.Delete(ctx, userID)
}

func validateNewPassword(pw string) error {
	if len(pw) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}
	var hasUpper, hasDigit bool
	for _, r := range pw {
		if unicode.IsUpper(r) {
			hasUpper = true
		}
		if unicode.IsDigit(r) {
			hasDigit = true
		}
	}
	if !hasUpper {
		return fmt.Errorf("password must contain at least one uppercase letter")
	}
	if !hasDigit {
		return fmt.Errorf("password must contain at least one digit")
	}
	return nil
}
