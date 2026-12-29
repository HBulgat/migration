package model

const (
	CodeSuccess       = 200
	CodeBadRequest    = 400
	CodeUnauthorized  = 401
	CodeNotFound      = 404
	CodeConflict      = 409
	CodeInternalError = 500
)

type Result[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

func OK[T any](data T) Result[T] {
	return Result[T]{
		Code:    CodeSuccess,
		Message: "success",
		Data:    data,
	}
}

func Fail(code int, msg string) Result[any] {
	return Result[any]{
		Code:    code,
		Message: msg,
	}
}

type PageData[T any] struct {
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Records  []T   `json:"records"`
}
