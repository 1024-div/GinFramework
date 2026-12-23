package response

type UserLoginResponse struct {
	Token string `json:"token"`
}

type UserRegisterResponse struct {
	OK bool `json:"ok"`
}
