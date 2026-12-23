package errorEnum

import "gin_framework/pkg/customError"

var (
	UserLoginError    = customError.Error{Code: "100001", Message: "用户登录失败！"}
	UserRegisterError = customError.Error{Code: "100002", Message: "用户注册失败！"}
)
