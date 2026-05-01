package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/libio/internal/domain/apperror"
	"github.com/libio/internal/domain/entity"
	"github.com/libio/internal/domain/repository"
	"github.com/libio/internal/infrastructure/config"
	emailsvc "github.com/libio/internal/infrastructure/email"
	jwtpkg "github.com/libio/internal/infrastructure/jwt"
	"golang.org/x/crypto/bcrypt"
)

const (
	maxFailedAttempts = 5
	lockDuration      = 15 * time.Minute
	verifyTokenTTL    = 24 * time.Hour
	resetTokenTTL     = 1 * time.Hour
)

type Usecase struct {
	userRepo    repository.UserRepository
	tokenRepo   repository.RefreshTokenRepository
	profileRepo repository.ProfileRepository
	cfg         *config.Config
	email       emailsvc.Service
}

func NewUsecase(
	userRepo repository.UserRepository,
	tokenRepo repository.RefreshTokenRepository,
	profileRepo repository.ProfileRepository,
	cfg *config.Config,
	email emailsvc.Service,
) *Usecase {
	return &Usecase{
		userRepo:    userRepo,
		tokenRepo:   tokenRepo,
		profileRepo: profileRepo,
		cfg:         cfg,
		email:       email,
	}
}

func (u *Usecase) Register(ctx context.Context, in RegisterInput) error {
	if err := validatePassword(in.Password); err != nil {
		return err
	}
	existing, err := u.userRepo.FindByEmail(ctx, strings.ToLower(in.Email))
	if err != nil {
		return err
	}
	if existing != nil {
		return apperror.ErrEmailAlreadyExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	verifyToken, err := generateToken()
	if err != nil {
		return err
	}
	expiry := time.Now().Add(verifyTokenTTL)

	user := &entity.User{
		Email:             strings.ToLower(in.Email),
		PasswordHash:      string(hash),
		VerifyToken:       verifyToken,
		VerifyTokenExpiry: &expiry,
	}
	if err := u.userRepo.Create(ctx, user); err != nil {
		return err
	}

	username, err := u.generateUsername(ctx, user.Email)
	if err != nil {
		return err
	}
	profile := &entity.Profile{
		UserID:      user.ID,
		Username:    username,
		DisplayName: strings.Split(user.Email, "@")[0],
	}
	if err := u.profileRepo.Create(ctx, profile); err != nil {
		return err
	}

	_ = u.email.SendVerificationEmail(ctx, user.Email, verifyToken)
	return nil
}

func (u *Usecase) Login(ctx context.Context, in LoginInput, deviceInfo, ip string) (*TokenPair, error) {
	user, err := u.userRepo.FindByEmail(ctx, strings.ToLower(in.Email))
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, apperror.ErrInvalidCredentials
	}
	if user.Status == entity.UserStatusSuspended {
		return nil, apperror.ErrAccountSuspended
	}
	if !user.IsVerified {
		return nil, apperror.ErrAccountNotVerified
	}
	if user.LockedUntil != nil && time.Now().Before(*user.LockedUntil) {
		return nil, apperror.ErrAccountLocked
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)); err != nil {
		user.FailedLoginAttempts++
		if user.FailedLoginAttempts >= maxFailedAttempts {
			locked := time.Now().Add(lockDuration)
			user.LockedUntil = &locked
		}
		_ = u.userRepo.Update(ctx, user)
		return nil, apperror.ErrInvalidCredentials
	}

	user.FailedLoginAttempts = 0
	user.LockedUntil = nil
	if err := u.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}
	return u.issueTokenPair(ctx, user.ID, deviceInfo, ip)
}

func (u *Usecase) Logout(ctx context.Context, in LogoutInput) error {
	hash := hashToken(in.RefreshToken)
	token, err := u.tokenRepo.FindByTokenHash(ctx, hash)
	if err != nil {
		return err
	}
	if token == nil {
		return nil
	}
	return u.tokenRepo.RevokeByID(ctx, token.ID)
}

func (u *Usecase) RefreshToken(ctx context.Context, in RefreshInput, deviceInfo, ip string) (*TokenPair, error) {
	hash := hashToken(in.RefreshToken)
	stored, err := u.tokenRepo.FindByTokenHash(ctx, hash)
	if err != nil {
		return nil, err
	}
	if stored == nil || !stored.IsValid() {
		return nil, apperror.ErrUnauthorized
	}
	if err := u.tokenRepo.RevokeByID(ctx, stored.ID); err != nil {
		return nil, err
	}
	return u.issueTokenPair(ctx, stored.UserID, deviceInfo, ip)
}

func (u *Usecase) ForgotPassword(ctx context.Context, in ForgotPasswordInput) error {
	user, err := u.userRepo.FindByEmail(ctx, strings.ToLower(in.Email))
	if err != nil {
		return err
	}
	if user == nil {
		return nil // don't reveal existence
	}
	resetToken, err := generateToken()
	if err != nil {
		return err
	}
	expiry := time.Now().Add(resetTokenTTL)
	user.ResetToken = resetToken
	user.ResetTokenExpiry = &expiry
	if err := u.userRepo.Update(ctx, user); err != nil {
		return err
	}
	_ = u.email.SendPasswordResetEmail(ctx, user.Email, resetToken)
	return nil
}

func (u *Usecase) ResetPassword(ctx context.Context, in ResetPasswordInput) error {
	if err := validatePassword(in.NewPassword); err != nil {
		return err
	}
	user, err := u.userRepo.FindByResetToken(ctx, in.Token)
	if err != nil {
		return err
	}
	if user == nil || user.ResetTokenExpiry == nil || time.Now().After(*user.ResetTokenExpiry) {
		return apperror.ErrResetTokenExpired
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.PasswordHash = string(hash)
	user.ResetToken = ""
	user.ResetTokenExpiry = nil
	if err := u.userRepo.Update(ctx, user); err != nil {
		return err
	}
	return u.tokenRepo.RevokeAllByUserID(ctx, user.ID)
}

func (u *Usecase) VerifyEmail(ctx context.Context, token string) error {
	user, err := u.userRepo.FindByVerifyToken(ctx, token)
	if err != nil {
		return err
	}
	if user == nil || user.VerifyTokenExpiry == nil || time.Now().After(*user.VerifyTokenExpiry) {
		return apperror.ErrVerifyTokenExpired
	}
	user.IsVerified = true
	user.VerifyToken = ""
	user.VerifyTokenExpiry = nil
	return u.userRepo.Update(ctx, user)
}

// --- helpers ---

func (u *Usecase) issueTokenPair(ctx context.Context, userID, deviceInfo, ip string) (*TokenPair, error) {
	accessToken, err := jwtpkg.GenerateAccessToken(userID, u.cfg.JWT.Secret, u.cfg.JWT.AccessTTL)
	if err != nil {
		return nil, err
	}
	rawRefresh, err := jwtpkg.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}
	expiry := time.Now().Add(u.cfg.JWT.RefreshTTL)
	stored := &entity.RefreshToken{
		UserID:     userID,
		TokenHash:  hashToken(rawRefresh),
		DeviceInfo: deviceInfo,
		IPAddress:  ip,
		ExpiresAt:  expiry,
	}
	if err := u.tokenRepo.Create(ctx, stored); err != nil {
		return nil, err
	}
	return &TokenPair{AccessToken: accessToken, RefreshToken: rawRefresh}, nil
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

var usernameClean = regexp.MustCompile(`[^a-z0-9_]`)

func (u *Usecase) generateUsername(ctx context.Context, email string) (string, error) {
	prefix := strings.Split(email, "@")[0]
	base := usernameClean.ReplaceAllString(strings.ToLower(prefix), "_")
	if len(base) < 3 {
		base = "user_" + base
	}
	if len(base) > 25 {
		base = base[:25]
	}
	for i := 0; i <= 9; i++ {
		candidate := base
		if i > 0 {
			candidate = fmt.Sprintf("%s_%d", base, i)
		}
		taken, err := u.profileRepo.IsUsernameTaken(ctx, candidate, "")
		if err != nil {
			return "", err
		}
		if !taken {
			return candidate, nil
		}
	}
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s_%s", base, hex.EncodeToString(b)), nil
}

func validatePassword(pw string) error {
	if len(pw) < 8 {
		return errors.New("password must be at least 8 characters")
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
		return errors.New("password must contain at least one uppercase letter")
	}
	if !hasDigit {
		return errors.New("password must contain at least one digit")
	}
	return nil
}
