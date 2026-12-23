package customError

type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e Error) Error() string {
	return e.Message
}

func (e Error) WithMessage(message string) Error {
	e.Message = e.Message + message
	return e
}
