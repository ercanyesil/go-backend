package routes

import (
	"go-backend/handlers"
	"go-backend/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// Swagger UI: http://localhost:8080/swagger/index.html
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api/v1")
	{
		api.GET("/health", handlers.HealthCheck)

		// Auth (herkese açık)
		auth := api.Group("/Auth")
		{
			auth.POST("/Register", handlers.Register)
			auth.POST("/Login", handlers.Login)
		}

		// Users CRUD (token gerekli)
		users := api.Group("/Users")
		users.Use(middleware.AuthRequired())
		{
			users.GET("", handlers.GetUsers)
			users.GET("/:id", handlers.GetUser)
			users.POST("", handlers.CreateUser)
			users.PUT("/:id", handlers.UpdateUser)
			users.DELETE("/:id", handlers.DeleteUser)
		}
	}

	return r
}
