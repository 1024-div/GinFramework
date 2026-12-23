package implement

import (
	"gin_framework/api/dao/mapper"
	"gin_framework/api/dao/request"
	"gin_framework/api/dao/response"
	"gin_framework/api/errorEnum"
)

type UserLogic struct {
	userMapper mapper.IUserMapper
}

func NewUserLogic() *UserLogic {
	return &UserLogic{
		userMapper: mapper.NewUserMapper(),
	}
}

func (l *UserLogic) UserLogin(userLoginRequest *request.UserLoginRequest) (*response.UserLoginResponse, error) {
	userInfo, err := l.userMapper.UserLogin("test3")
	if err != nil {
		return nil, errorEnum.UserLoginError.WithMessage(err.Error())
	}
	return &response.UserLoginResponse{
		Token: userInfo.Email,
	}, nil
}

func (l *UserLogic) UserRegister(registerRequest *request.UserRegisterRequest) (*response.UserRegisterResponse, error) {
	if true {
		return nil, errorEnum.UserRegisterError
	}
	return &response.UserRegisterResponse{
		OK: false,
	}, nil
}
