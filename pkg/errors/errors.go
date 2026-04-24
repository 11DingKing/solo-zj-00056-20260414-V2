package errors

import (
	"fmt"
	"net/http"
	"runtime"
)

type ErrorCode string

const (
	InternalError      ErrorCode = "INTERNAL_ERROR"
	BadRequest         ErrorCode = "BAD_REQUEST"
	Unauthorized       ErrorCode = "UNAUTHORIZED"
	Forbidden          ErrorCode = "FORBIDDEN"
	NotFound           ErrorCode = "NOT_FOUND"
	Conflict           ErrorCode = "CONFLICT"
	InvalidAccessToken ErrorCode = "INVALID_ACCESS_TOKEN"
	UserNotFound       ErrorCode = "USER_NOT_FOUND"
	BookmarkNotFound   ErrorCode = "BOOKMARK_NOT_FOUND"
)

type AppError struct {
	Code       ErrorCode
	HTTPStatus int
	Message    string
	Err        error
	StackTrace string
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(code ErrorCode, httpStatus int, message string) *AppError {
	return &AppError{
		Code:       code,
		HTTPStatus: httpStatus,
		Message:    message,
		StackTrace: captureStackTrace(),
	}
}

func NewWithErr(code ErrorCode, httpStatus int, message string, err error) *AppError {
	return &AppError{
		Code:       code,
		HTTPStatus: httpStatus,
		Message:    message,
		Err:        err,
		StackTrace: captureStackTrace(),
	}
}

func NewInternal(message string, err error) *AppError {
	return NewWithErr(InternalError, http.StatusInternalServerError, message, err)
}

func NewBadRequest(message string) *AppError {
	return New(BadRequest, http.StatusBadRequest, message)
}

func NewUnauthorized(message string) *AppError {
	return New(Unauthorized, http.StatusUnauthorized, message)
}

func NewForbidden(message string) *AppError {
	return New(Forbidden, http.StatusForbidden, message)
}

func NewNotFound(message string) *AppError {
	return New(NotFound, http.StatusNotFound, message)
}

func IsAppError(err error) bool {
	_, ok := err.(*AppError)
	return ok
}

func AsAppError(err error) (*AppError, bool) {
	if appErr, ok := err.(*AppError); ok {
		return appErr, true
	}
	return nil, false
}

func captureStackTrace() string {
	buf := make([]byte, 4096)
	n := runtime.Stack(buf, false)
	return string(buf[:n])
}
