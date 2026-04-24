package http

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/zhashkevych/go-clean-architecture/auth"
	"github.com/zhashkevych/go-clean-architecture/pkg/errors"
	"github.com/zhashkevych/go-clean-architecture/pkg/httputil"
)

type AuthMiddleware struct {
	usecase auth.UseCase
}

func NewAuthMiddleware(usecase auth.UseCase) gin.HandlerFunc {
	return (&AuthMiddleware{
		usecase: usecase,
	}).Handle
}

func (m *AuthMiddleware) Handle(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		err := errors.NewUnauthorized("Missing authorization header")
		httputil.HandleError(c, err)
		c.Abort()
		return
	}

	headerParts := strings.Split(authHeader, " ")
	if len(headerParts) != 2 {
		err := errors.NewUnauthorized("Invalid authorization header format")
		httputil.HandleError(c, err)
		c.Abort()
		return
	}

	if headerParts[0] != "Bearer" {
		err := errors.NewUnauthorized("Invalid authorization scheme")
		httputil.HandleError(c, err)
		c.Abort()
		return
	}

	user, err := m.usecase.ParseToken(c.Request.Context(), headerParts[1])
	if err != nil {
		httputil.HandleError(c, err)
		c.Abort()
		return
	}

	c.Set(auth.CtxUserKey, user)
	c.Set(auth.CtxUserIDKey, user.ID)
}
