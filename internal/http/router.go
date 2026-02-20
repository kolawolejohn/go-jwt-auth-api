package httpserver

import (
	"go_auth/internal/app"
	"go_auth/internal/auth"
	httpmw "go_auth/internal/http/middleware"
	"go_auth/internal/product"
	"go_auth/internal/user"
	"time"

	"github.com/gin-gonic/gin"
)

func NewRouter(a *app.App) *gin.Engine {
	r := gin.New()

	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/health", health)

	api := r.Group("/api/v1")

	loginLimiter := httpmw.RateLimit(httpmw.RateLimiterConfig{
		Redis:     a.Redis,
		Requests:  5,
		Window:    1 * time.Minute,
		KeyPrefix: "rl",
	})

	auth.RegisterRoutes(api, a, loginLimiter)

	userRepo := user.NewRepo(a.MongoClient.DB)

	authMiddleware := httpmw.AuthRequired(a.Config.JWT_SECRET, userRepo)
	requireAdmin := httpmw.RequireAdmin()

	user.RegisterRoutes(api, a, authMiddleware, requireAdmin)
	product.RegisterRoutes(api, a, authMiddleware, requireAdmin)

	return r
}
