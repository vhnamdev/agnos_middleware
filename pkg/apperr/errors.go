package apperr

import (
	"net/http"
)

type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Log     string `json:"-"`
}

func (e *AppError) Error() string {
	return e.Message
}

func New(code int, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
	}
}

// Wrap internal error
func Wrap(err error, code int, message string) *AppError {
	logMsg := ""
	if err != nil {
		logMsg = err.Error()
	}
	return &AppError{
		Code:    code,
		Message: message,
		Log:     logMsg,
	}
}

// 400
func BadRequest(message string) *AppError {
	return New(http.StatusBadRequest, message)
}

// 401
func Unauthorized(message string) *AppError {
	return New(http.StatusUnauthorized, message)
}

// 403
func Forbidden(message string) *AppError {
	return New(http.StatusForbidden, message)
}

// 404
func NotFound(message string) *AppError {
	return New(http.StatusNotFound, message)
}

