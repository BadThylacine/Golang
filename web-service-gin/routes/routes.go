package routes

import (
	"example/web-service-gin/handlers"
	"example/web-service-gin/service"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all routes for the application.
func SetupRoutes(router *gin.Engine) {
	// Initialize services
	albumService := service.NewAlbumService()

	// Initialize handlers
	albumHandler := handlers.NewAlbumHandler(albumService)
	homeHandler := handlers.NewHomeHandler()

	// Home route
	router.GET("/", homeHandler.GetMainPage)

	// Album routes
	api := router.Group("/albums")
	{
		api.GET("", albumHandler.GetAlbums)
		api.GET("/:id", albumHandler.GetAlbumByID)
		api.POST("", albumHandler.CreateAlbum)
		api.PUT("/:id", albumHandler.UpdateAlbum)
		api.DELETE("/:id", albumHandler.DeleteAlbum)
	}
}
