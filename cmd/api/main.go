package main

import (
	"os"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	deliveryhttp "github.com/libio/internal/delivery/http"
	"github.com/libio/internal/delivery/http/handler"
	"github.com/libio/internal/domain/entity"
	"github.com/libio/internal/infrastructure/config"
	"github.com/libio/internal/infrastructure/database"
	emailsvc "github.com/libio/internal/infrastructure/email"
	"github.com/libio/internal/infrastructure/storage"
	postgresrepo "github.com/libio/internal/repository/postgres"
	analyticsusecase "github.com/libio/internal/usecase/analytics"
	authusecase "github.com/libio/internal/usecase/auth"
	linkusecase "github.com/libio/internal/usecase/link"
	userusecase "github.com/libio/internal/usecase/user"
)

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}

	db, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to postgres")
	}

	// Auto-migrate schema
	if err := db.AutoMigrate(
		&entity.User{},
		&entity.RefreshToken{},
		&entity.Profile{},
		&entity.LinkItem{},
		&entity.PageViewEvent{},
		&entity.LinkClickEvent{},
	); err != nil {
		log.Fatal().Err(err).Msg("failed to run migrations")
	}

	// Infrastructure
	stor := storage.New(cfg)
	emailService := emailsvc.NewStubService(cfg.App.FrontendURL)

	// Repositories
	userRepo := postgresrepo.NewUserRepository(db)
	tokenRepo := postgresrepo.NewRefreshTokenRepository(db)
	profileRepo := postgresrepo.NewProfileRepository(db)
	linkRepo := postgresrepo.NewLinkRepository(db)
	analyticsRepo := postgresrepo.NewAnalyticsRepository(db)

	// Use cases
	authUC := authusecase.NewUsecase(userRepo, tokenRepo, profileRepo, cfg, emailService)
	userUC := userusecase.NewUsecase(profileRepo, userRepo, stor)
	linkUC := linkusecase.NewUsecase(linkRepo, profileRepo, cfg)
	analyticsUC := analyticsusecase.NewUsecase(analyticsRepo, profileRepo)

	// Handlers
	authHandler := handler.NewAuthHandler(authUC)
	userHandler := handler.NewUserHandler(userUC)
	linkHandler := handler.NewLinkHandler(linkUC)
	publicHandler := handler.NewPublicHandler(profileRepo, linkRepo)
	analyticsHandler := handler.NewAnalyticsHandler(analyticsUC)
	sessionHandler := handler.NewSessionHandler(tokenRepo)

	// Router
	router := deliveryhttp.NewRouter(
		authHandler,
		userHandler,
		linkHandler,
		publicHandler,
		analyticsHandler,
		sessionHandler,
		cfg.JWT.Secret,
		cfg.App.FrontendURL,
	)

	engine := gin.New()
	router.Setup(engine)

	addr := ":" + cfg.Server.Port
	log.Info().Str("addr", addr).Msg("starting server")
	if err := engine.Run(addr); err != nil {
		log.Fatal().Err(err).Msg("server error")
	}
}