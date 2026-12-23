package user

import (
	rep "gin_framework/api/controller/response"
	"gin_framework/api/dao/request"
	"gin_framework/api/logic"
	"gin_framework/api/logic/implement"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	userLogic logic.IUserLogic
}

func NewUserController() *UserController {
	return &UserController{userLogic: implement.NewUserLogic()}
}

func (c *UserController) UserLogin(ctx *gin.Context) {
	userLogin := &request.UserLoginRequest{}
	if err := ctx.ShouldBindBodyWithJSON(userLogin); err != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"code": 501,
			"msg":  err.Error(),
		})
	}
	info, err := c.userLogic.UserLogin(userLogin)
	if err != nil {
		rep.Response(ctx, 501, err)
	}
	rep.Response(ctx, 200, info)
}

func (c *UserController) UserRegister(ctx *gin.Context) {
	userRegister := &request.UserRegisterRequest{}
	if err := ctx.ShouldBindBodyWithJSON(userRegister); err != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"code": 501,
			"msg":  err.Error(),
		})
	}
	info, err := c.userLogic.UserRegister(userRegister)
	if err != nil {
		rep.Response(ctx, 501, err)
		return
	}
	rep.Response(ctx, 200, info)
}
