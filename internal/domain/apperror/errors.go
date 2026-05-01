package apperror

import "errors"

var (
	ErrNotFound               = errors.New("not found")
	ErrEmailAlreadyExists     = errors.New("email already exists")
	ErrUsernameAlreadyTaken   = errors.New("username already taken")
	ErrInvalidCredentials     = errors.New("invalid credentials")
	ErrAccountNotVerified     = errors.New("account not verified, please check your email")
	ErrAccountLocked          = errors.New("account temporarily locked due to too many failed attempts")
	ErrAccountSuspended       = errors.New("account suspended")
	ErrLinkLimitExceeded      = errors.New("link limit exceeded for free plan")
	ErrUsernameChangeCooldown = errors.New("username can only be changed once every 30 days")
	ErrResetTokenExpired      = errors.New("reset link has expired or already been used")
	ErrVerifyTokenExpired     = errors.New("verification link has expired")
	ErrUnauthorized           = errors.New("unauthorized")
)
