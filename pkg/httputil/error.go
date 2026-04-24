package httputil

import (
	"log"
	"net/http"
	"runtime"

	"github.com/gin-gonic/gin"
	"github.com/zhashkevych/go-clean-architecture/auth"
	"github.com/zhashkevych/go-clean-architecture/models"
	"github.com/zhashkevych/go-clean-architecture/pkg/errors"
	"github.com/zhashkevych/go-clean-architecture/pkg/requestid"
)

type ErrorResponse struct {
	ErrorCode  string `json:"error_code"`
	Message    string `json:"message"`
	RequestID  string `json:"request_id,omitempty"`
}

func HandleError(c *gin.Context, err error) {
	requestID := requestid.GetRequestID(c)
	userID := getUserID(c)

	if appErr, ok := errors.AsAppError(err); ok {
		logError("APP_ERROR", requestID, userID, string(appErr.Code), appErr.Message, appErr.StackTrace)

		c.JSON(appErr.HTTPStatus, ErrorResponse{
			ErrorCode: string(appErr.Code),
			Message:   appErr.Message,
			RequestID: requestID,
		})
		return
	}

	stackTrace := captureStackTrace()
	logError("INTERNAL_ERROR", requestID, userID, string(errors.InternalError), err.Error(), stackTrace)

	c.JSON(http.StatusInternalServerError, ErrorResponse{
		ErrorCode: string(errors.InternalError),
		Message:   "An unexpected error occurred",
		RequestID: requestID,
	})
}

func HandleBadRequest(c *gin.Context, message string) {
	requestID := requestid.GetRequestID(c)
	userID := getUserID(c)
	stackTrace := captureStackTrace()

	logError("BAD_REQUEST", requestID, userID, string(errors.BadRequest), message, stackTrace)

	c.JSON(http.StatusBadRequest, ErrorResponse{
		ErrorCode: string(errors.BadRequest),
		Message:   message,
		RequestID: requestID,
	})
}

func logError(errorType, requestID, userID, errorCode, message, stackTrace string) {
	log.Printf(
		`{"type":"%s","request_id":"%s","user_id":"%s","error_code":"%s","message":"%s","stack_trace":"%s"}`,
		errorType,
		requestID,
		userID,
		errorCode,
		message,
		escapeJSON(stackTrace),
	)
}

func getUserID(c *gin.Context) string {
	if userIDValue, exists := c.Get(auth.CtxUserIDKey); exists {
		if userID, ok := userIDValue.(string); ok {
			return userID
		}
	}

	userValue, exists := c.Get(auth.CtxUserKey)
	if !exists {
		return ""
	}

	user, ok := userValue.(*models.User)
	if !ok {
		return ""
	}

	return user.ID
}

func captureStackTrace() string {
	buf := make([]byte, 4096)
	n := runtime.Stack(buf, false)
	return string(buf[:n])
}

func escapeJSON(s string) string {
	result := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		b := s[i]
		switch b {
		case '"':
			result = append(result, '\\', '"')
		case '\\':
			result = append(result, '\\', '\\')
		case '\n':
			result = append(result, '\\', 'n')
		case '\r':
			result = append(result, '\\', 'r')
		case '\t':
			result = append(result, '\\', 't')
		default:
			result = append(result, b)
		}
	}
	return string(result)
}
