package logic

import (
	"gin_framework/api/dao/request"
	"gin_framework/api/dao/response"
)

type IUserLogic interface {
	UserLogin(*request.UserLoginRequest) (*response.UserLoginResponse, error)
	UserRegister(registerRequest *request.UserRegisterRequest) (*response.UserRegisterResponse, error)
}
