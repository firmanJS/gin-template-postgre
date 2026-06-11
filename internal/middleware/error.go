package middleware

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/fimz/gin-postgre-template/internal/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
)

type AppError struct {
	Code    int            `json:"-"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

func (e *AppError) Error() string {
	return e.Message
}

func NewBadRequest(msg string) *AppError {
	return &AppError{Code: http.StatusBadRequest, Message: msg}
}

func NewNotFound(msg string) *AppError {
	return &AppError{Code: http.StatusNotFound, Message: msg}
}

func NewInternalError(msg string) *AppError {
	return &AppError{Code: http.StatusInternalServerError, Message: msg}
}

func NewConflict(msg string) *AppError {
	return &AppError{Code: http.StatusConflict, Message: msg}
}

func NewValidationError(details map[string]any) *AppError {
	return &AppError{Code: http.StatusUnprocessableEntity, Message: "Validation failed", Details: details}
}

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			return
		}

		err := c.Errors.Last().Err

		log := logrus.WithError(err).WithFields(logrus.Fields{
			"method":    c.Request.Method,
			"path":      c.Request.URL.Path,
			"client_ip": c.ClientIP(),
		})

		switch e := err.(type) {
		case *AppError:
			log.Warn("app error")
			response.Error(c, e.Code, e.Message)
		case validator.ValidationErrors:
			log.Warn("validation error")
			msgs := make([]string, 0, len(e))
			for _, fe := range e {
				msgs = append(msgs, validationMessage(fe))
			}
			response.Error(c, http.StatusUnprocessableEntity, msgs)
		default:
			if errors.Is(err, io.EOF) {
				log.Warn("empty request body")
				response.Error(c, http.StatusBadRequest, "Request body tidak boleh kosong")
				return
			}

			var syntaxErr *json.SyntaxError
			if errors.As(err, &syntaxErr) {
				log.Warn("invalid JSON syntax")
				response.Error(c, http.StatusBadRequest, "Format JSON tidak valid")
				return
			}

			var unmarshalErr *json.UnmarshalTypeError
			if errors.As(err, &unmarshalErr) {
				log.Warn("JSON type mismatch")
				response.Error(c, http.StatusBadRequest, "Format data tidak sesuai")
				return
			}

			log.Error("unhandled error")
			response.Error(c, http.StatusInternalServerError, "Internal server error")
		}
	}
}

func validationMessage(fe validator.FieldError) string {
	field := strings.ToLower(fe.Field())
	switch fe.ActualTag() {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", field, fe.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s characters", field, fe.Param())
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", field, fe.Param())
	case "email":
		return fmt.Sprintf("%s must be a valid email", field)
	case "len":
		return fmt.Sprintf("%s must be exactly %s characters", field, fe.Param())
	default:
		return fmt.Sprintf("%s is not valid", field)
	}
}

func RecoveryHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				logrus.WithField("recover", r).Error("panic recovered")
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"status":  false,
					"message": "Internal server error",
					"data":    nil,
				})
			}
		}()
		c.Next()
	}
}
