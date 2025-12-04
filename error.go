package api

type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *Error) SetMessage(Message string) *Error {
	e.Message = Message
	return e
}

func (e *Error) SetCode(code int) *Error {
	e.Code = code
	return e
}

func (e Error) Error() string {
	return e.Message
}

// 1. 公共错误
var Success = Error{
	Code:    1,
	Message: "成功",
}

var Fail = Error{
	Code:    -1,
	Message: "失败",
}

// 2.参数异常
var ErrorParam = Error{
	Code:    10000,
	Message: "参数异常",
}

// 3.业务异常
var ErrorLOgic = Error{
	Code:    20000,
	Message: "业务异常",
}

// 4.缓存异常
var ErrorCache = Error{
	Code:    30000,
	Message: "缓存异常",
}

// 5.数据库异常
var ErrorDB = Error{
	Code:    40000,
	Message: "数据库异常",
}

// 6.第三方异常
var ErrorThird = Error{
	Code:    50000,
	Message: "第三方异常",
}
