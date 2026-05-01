package http

import (
	"github.com/gin-gonic/gin"
	"github.com/libio/internal/delivery/http/handler"
	"github.com/libio/internal/delivery/http/middleware"
)

type Router struct {
	auth      *handler.AuthHandler
	user      *handler.UserHandler
	link      *handler.LinkHandler
	public    *handler.PublicHandler
	analytics *handler.AnalyticsHandler
	session   *handler.SessionHandler
	jwtSecret string
	frontendURL string
}

func NewRouter(
	auth *handler.AuthHandler,
	user *handler.UserHandler,
	link *handler.LinkHandler,
	public *handler.PublicHandler,
	analytics *handler.AnalyticsHandler,
	session *handler.SessionHandler,
	jwtSecret string,
	frontendURL string,
) *Router {
	return &Router{
		auth:        auth,
		user:        user,
		link:        link,
		public:      public,
		analytics:   analytics,
		session:     session,
		jwtSecret:   jwtSecret,
		frontendURL: frontendURL,
	}
}

func (r *Router) Setup(e *gin.Engine) {
	e.Use(middleware.CORS([]string{r.frontendURL}))
	e.Use(middleware.Logger())
	e.Use(gin.Recovery())

	e.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	v1 := e.Group("/api/v1")

	// Auth (public)
	authGroup := v1.Group("/auth")
	{
		authGroup.POST("/register", r.auth.Register)
		authGroup.POST("/login", r.auth.Login)
		authGroup.POST("/refresh", r.auth.RefreshToken)
		authGroup.POST("/forgot-password", r.auth.ForgotPassword)
		authGroup.POST("/reset-password", r.auth.ResetPassword)
		authGroup.GET("/verify-email", r.auth.VerifyEmail)
	}

	// Auth (protected)
	authProtected := v1.Group("/auth", middleware.Auth(r.jwtSecret))
	{
		authProtected.POST("/logout", r.auth.Logout)
	}

	// Analytics (public — called from Next.js Route Handler)
	analyticsPublic := v1.Group("/analytics")
	{
		analyticsPublic.POST("/pageview", r.analytics.RecordPageView)
		analyticsPublic.POST("/click", r.analytics.RecordLinkClick)
	}

	// Public profiles
	v1.GET("/public/:username", r.public.GetPublicProfile)
	v1.GET("/profile/check-username", r.user.CheckUsername)

	// Protected routes
	protected := v1.Group("/", middleware.Auth(r.jwtSecret))
	{
		// Profile
		protected.GET("/profile", r.user.GetProfile)
		protected.PUT("/profile", r.user.UpdateProfile)
		protected.PUT("/profile/avatar", r.user.UpdateAvatar)
		protected.PUT("/profile/password", r.user.ChangePassword)
		protected.DELETE("/profile", r.user.DeleteAccount)

		// Links
		protected.GET("/links", r.link.GetLinks)
		protected.POST("/links", r.link.CreateLink)
		protected.PUT("/links/reorder", r.link.ReorderLinks)
		protected.PUT("/links/:id", r.link.UpdateLink)
		protected.DELETE("/links/:id", r.link.DeleteLink)
		protected.PATCH("/links/:id/toggle", r.link.ToggleLink)

		// Analytics (authenticated)
		protected.GET("/analytics/stats", r.analytics.GetStats)
		protected.GET("/analytics/links", r.analytics.GetLinkStats)

		// Sessions
		protected.GET("/sessions", r.session.ListSessions)
		protected.DELETE("/sessions/:id", r.session.RevokeSession)
	}
}
