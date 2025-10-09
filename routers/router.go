package routers

import (
	"task/auth"
	"task/controller"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	api := r.Group("/api/v1")
	api.Use(auth.SimpleAuthMiddleware())
	{
		api.POST("/users", controller.CreateUser)
		r.GET("/users", controller.GetAllUsers)
		r.GET("/users/:id", controller.GetUser)
		r.PUT("/users/:id", controller.UpdateUser)
		r.DELETE("/users/:id", controller.DeleteUser)
	}

	return r
}
