package routers

import (
	"task/auth"
	"task/controller"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	r.Use(auth.SimpleAuthMiddleware())

	//api := router.Group("/api/v1")
	{
		r.POST("/users", controller.CreateUser)
		r.GET("/users", controller.GetAllUsers)
		r.GET("/users/:id", controller.GetUser)
		r.PUT("/users/:id", controller.UpdateUser)
		r.DELETE("/users/:id", controller.DeleteUser)
	}

	return r
}
