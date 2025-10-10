package routers

import (
	"task/auth"
	"task/controller"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	api := r.Group("/api/v1")
	api.Use(auth.AuthMiddleware())
	{
		api.POST("/users", controller.CreateUser)
		api.GET("/users", controller.GetAllUsers)
		api.GET("/users/:id", controller.GetUser)
		api.PUT("/users/:id", controller.UpdateUser)
		api.DELETE("/users/:id", controller.DeleteUser)
	}

	return r
}