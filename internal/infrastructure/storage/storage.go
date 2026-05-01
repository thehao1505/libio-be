package storage

import (
	"context"
	"fmt"
	"io"

	"github.com/libio/internal/infrastructure/config"
	"github.com/rs/zerolog/log"
)

type Storage interface {
	Upload(ctx context.Context, key string, r io.Reader, contentType string) (string, error)
	Delete(ctx context.Context, key string) error
	GetURL(key string) string
}

type stubStorage struct {
	publicURL string
	bucket    string
}

func New(cfg *config.Config) Storage {
	if cfg.Storage.Endpoint == "" {
		log.Warn().Msg("no storage endpoint configured, using stub storage")
		return &stubStorage{publicURL: cfg.Storage.PublicURL, bucket: cfg.Storage.Bucket}
	}
	// TODO: wire real S3/R2 client when STORAGE_ENDPOINT is set
	return &stubStorage{publicURL: cfg.Storage.PublicURL, bucket: cfg.Storage.Bucket}
}

func (s *stubStorage) Upload(_ context.Context, key string, _ io.Reader, contentType string) (string, error) {
	log.Info().Str("key", key).Str("content_type", contentType).Msg("stub storage: upload")
	return s.GetURL(key), nil
}

func (s *stubStorage) Delete(_ context.Context, key string) error {
	log.Info().Str("key", key).Msg("stub storage: delete")
	return nil
}

func (s *stubStorage) GetURL(key string) string {
	if s.publicURL != "" {
		return fmt.Sprintf("%s/%s", s.publicURL, key)
	}
	return fmt.Sprintf("https://storage.libio.com/%s", key)
}
