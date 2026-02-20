package auth

import (
	"go_auth/internal/app"
	"go_auth/internal/user"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(api *gin.RouterGroup, a *app.App, loginMiddleware gin.HandlerFunc) {
	userRepo := user.NewRepo(a.MongoClient.DB)
	service := NewService(userRepo, a.Config.JWT_SECRET)
	handler := NewHandler(service)

	routes := api.Group("/auth")
	routes.POST("/register", handler.Register)
	routes.POST("/login", loginMiddleware, handler.Login)
}
