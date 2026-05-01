package config

import (
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Storage  StorageConfig
	App      AppConfig
}

type ServerConfig struct {
	Port string
}

type DatabaseConfig struct {
	URL string
}

type JWTConfig struct {
	Secret     string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

type StorageConfig struct {
	Endpoint        string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
	Region          string
	PublicURL       string
}

type AppConfig struct {
	FrontendURL   string
	BaseDomain    string
	FreeLinkLimit int
}

func Load() (*Config, error) {
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")
	viper.AutomaticEnv()
	_ = viper.ReadInConfig()

	viper.SetDefault("PORT", "8080")
	viper.SetDefault("JWT_ACCESS_TTL", "15m")
	viper.SetDefault("JWT_REFRESH_TTL", "720h")
	viper.SetDefault("FREE_LINK_LIMIT", 10)
	viper.SetDefault("FRONTEND_URL", "http://localhost:3000")
	viper.SetDefault("BASE_DOMAIN", "libio.com")
	viper.SetDefault("STORAGE_REGION", "auto")

	accessTTL, err := time.ParseDuration(viper.GetString("JWT_ACCESS_TTL"))
	if err != nil {
		return nil, err
	}
	refreshTTL, err := time.ParseDuration(viper.GetString("JWT_REFRESH_TTL"))
	if err != nil {
		return nil, err
	}

	return &Config{
		Server: ServerConfig{
			Port: viper.GetString("PORT"),
		},
		Database: DatabaseConfig{
			URL: viper.GetString("DB_URL"),
		},
		JWT: JWTConfig{
			Secret:     viper.GetString("JWT_SECRET"),
			AccessTTL:  accessTTL,
			RefreshTTL: refreshTTL,
		},
		Storage: StorageConfig{
			Endpoint:        viper.GetString("STORAGE_ENDPOINT"),
			Bucket:          viper.GetString("STORAGE_BUCKET"),
			AccessKeyID:     viper.GetString("STORAGE_ACCESS_KEY"),
			SecretAccessKey: viper.GetString("STORAGE_SECRET_KEY"),
			Region:          viper.GetString("STORAGE_REGION"),
			PublicURL:       viper.GetString("STORAGE_PUBLIC_URL"),
		},
		App: AppConfig{
			FrontendURL:   viper.GetString("FRONTEND_URL"),
			BaseDomain:    viper.GetString("BASE_DOMAIN"),
			FreeLinkLimit: viper.GetInt("FREE_LINK_LIMIT"),
		},
	}, nil
}
