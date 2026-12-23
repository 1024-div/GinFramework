package user

import "github.com/gin-gonic/gin"

func InitUserController(server *gin.Engine) {
	userController := NewUserController()
	userRouter := server.Group("/user")

	userRouter.POST("/login", userController.UserLogin)
	userRouter.POST("/register", userController.UserRegister)
}
