package auth

import (
	"github.com/zhashkevych/go-clean-architecture/pkg/errors"
)

var (
	ErrUserNotFound       = errors.New(errors.UserNotFound, 401, "user not found")
	ErrInvalidAccessToken = errors.New(errors.InvalidAccessToken, 401, "invalid access token")
)
