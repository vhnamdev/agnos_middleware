package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/vuhoangnam/agnos-middleware/pkg/apperr"
	"github.com/vuhoangnam/agnos-middleware/pkg/token"
)

func Protected(tokenMaster *token.TokenMaster) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			err := apperr.Unauthorized("Authorization header is not provided")
			c.AbortWithStatusJSON(http.StatusUnauthorized, err)
			return
		}

		fields := strings.Fields(authHeader)

		if len(fields) < 2 || strings.ToLower(fields[0]) != "bearer" {
			err := apperr.Unauthorized("Invalid authorization header format")
			c.AbortWithStatusJSON(http.StatusUnauthorized, err)
			return
		}
		accessToken := fields[1]

		payload, err := tokenMaster.VerifyAccessToken(accessToken)

		if err != nil {
			unauthErr := apperr.Unauthorized(err.Error())
			c.AbortWithStatusJSON(http.StatusUnauthorized, unauthErr)
			return
		}
		c.Set("staffID", payload.StaffID)
		c.Set("hospital", payload.Hospital)
		c.Next()
	}
}
