package email

import (
	"context"

	"github.com/rs/zerolog/log"
)

type Service interface {
	SendVerificationEmail(ctx context.Context, to, token string) error
	SendPasswordResetEmail(ctx context.Context, to, token string) error
}

type stubService struct {
	appURL string
}

func NewStubService(appURL string) Service {
	return &stubService{appURL: appURL}
}

func (s *stubService) SendVerificationEmail(_ context.Context, to, token string) error {
	log.Info().
		Str("to", to).
		Str("url", s.appURL+"/auth/verify-email?token="+token).
		Msg("email: verify account")
	return nil
}

func (s *stubService) SendPasswordResetEmail(_ context.Context, to, token string) error {
	log.Info().
		Str("to", to).
		Str("url", s.appURL+"/auth/reset-password?token="+token).
		Msg("email: password reset")
	return nil
}
