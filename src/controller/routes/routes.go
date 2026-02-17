package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/victorlavila/Crud-Golang/src/controller"
)

func InitRouts(r *gin.RouterGroup) {
	r.GET("/user/:userId", controller.FindUserById)
	r.GET("/user/:userEmail", controller.FindUserByEmail)
	r.POST("/user", controller.CreateUser)
	r.PUT("/user/:userId", controller.UpdateUser)
	r.DELETE("/user/:userId", controller.DeleatUser)
}
