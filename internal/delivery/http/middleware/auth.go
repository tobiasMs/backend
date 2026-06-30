package middleware

import (
	"backend/pkg/jwt"
	"backend/pkg/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.ErrorJSON(c, http.StatusUnauthorized, "Token otorisasi diperlukan")
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.ErrorJSON(c, http.StatusUnauthorized, "Format token tidak valid (harus Bearer <token>)")
			c.Abort()
			return
		}

		tokenStr := parts[1]
		claims, err := jwt.ValidateToken(tokenStr)
		if err != nil {
			response.ErrorJSON(c, http.StatusUnauthorized, "Token kedaluwarsa atau tidak valid")
			c.Abort()
			return
		}

		// Check role if roles are specified
		if len(roles) > 0 {
			roleAllowed := false
			for _, role := range roles {
				if claims.Role == role {
					roleAllowed = true
					break
				}
			}

			if !roleAllowed {
				response.ErrorJSON(c, http.StatusForbidden, "Anda tidak memiliki akses ke resource ini")
				c.Abort()
				return
			}
		}

		c.Set("userID", claims.UserID)
		c.Set("role", claims.Role)
		c.Next()
	}
}
