package bootstrap

import (
	authDelivery "mkp-backend-test/internal/apps/auth/delivery/http"
	showtimeDelivery "mkp-backend-test/internal/apps/showtimes/delivery/http"
	"mkp-backend-test/internal/shared/auth"

	"github.com/gin-gonic/gin"
)

func SetupRouter(authHandler *authDelivery.AuthHandler, stHandler *showtimeDelivery.ShowtimeHandler) *gin.Engine {
	r := gin.Default()
	r.Static("/swagger", "./docs")

	api := r.Group("/api/v1")
	{
		api.POST("/login", authHandler.Login)
		api.GET("/movies", stHandler.GetMovies)
		api.GET("/studios", stHandler.GetStudios)
	}

	protected := api.Group("/showtimes")
	protected.Use(auth.RequireAuth())
	{
		protected.POST("/", stHandler.Create)
		protected.GET("/", stHandler.GetAll)
		protected.PUT("/:id", stHandler.Update)
		protected.DELETE("/:id", stHandler.Delete)
	}

	return r
}
