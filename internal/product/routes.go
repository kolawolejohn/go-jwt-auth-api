package product

import (
	"go_auth/internal/app"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(api *gin.RouterGroup, a *app.App, authMiddleware gin.HandlerFunc, requireAdmin gin.HandlerFunc) {
	repo := NewRepo(a.MongoClient.DB)
	service := NewService(repo)
	handler := NewHandler(service)

	public := api.Group("/products")
	public.GET("", handler.List)
	public.GET("/:id", handler.GetByID)

	admin := api.Group("/admin/products")
	admin.Use(authMiddleware, requireAdmin)
	admin.POST("", handler.Create)
	admin.PATCH("/:id", handler.Update)
	admin.DELETE("/:id", handler.Delete)
}
