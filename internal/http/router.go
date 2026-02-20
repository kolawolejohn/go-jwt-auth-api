package httpserver

import (
	"go_auth/internal/app"
	"go_auth/internal/auth"
	httpmw "go_auth/internal/http/middleware"
	"go_auth/internal/product"
	"go_auth/internal/user"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func NewRouter(a *app.App) *gin.Engine {
	r := gin.New()

	r.Use(httpmw.RequestID())

	if a.Logger != nil {
		r.Use(httpmw.RequestLogger(a.Logger))
	}

	r.Use(httpmw.Metrics(), gin.Recovery())

	r.GET("/health", health)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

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
