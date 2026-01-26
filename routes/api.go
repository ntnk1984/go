package routes

import (
	"gin-postgres-api/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterApiRoutes(r *gin.Engine) {
	api := r.Group("/api")
	{
		api.GET("/ping", controllers.Ping)
		api.GET("/users/:name", controllers.GetUser)
		api.POST("/login", controllers.Login)
		api.GET("/users", controllers.GetUsers)
		api.GET("/users/paging", controllers.GetUsersPaging)

	}
}
