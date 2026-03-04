package middleware

import (
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/vuhoangnam/agnos-middleware/pkg/apperr"
)

func GlobalErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			code := http.StatusInternalServerError
			message := "Internal Server Error"

			if _, ok := err.(validator.ValidationErrors); ok || errors.Is(err, io.EOF) {
				code = http.StatusBadRequest
				message = "Data input is not valid"
			}

			var e *apperr.AppError
			if errors.As(err, &e) {
				code = e.Code
				message = e.Message
			} else {
				message = err.Error()
				code = http.StatusBadRequest
			}

			c.AbortWithStatusJSON(code, gin.H{
				"status":  "Error",
				"code":    code,
				"message": message,
			})
		}
	}
}
