package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// =====================================
// Role Checking Middleware
// =====================================

func RoleMiddleware(allowedRoles ...string) gin.HandlerFunc {

	return func(c *gin.Context) {

		role, exists := c.Get("role")

		if !exists {

			c.JSON(
				http.StatusUnauthorized,
				gin.H{
					"error": "Role not found",
				},
			)

			c.Abort()

			return

		}

		userRole := role.(string)

		allowed := false

		for _, allowedRole := range allowedRoles {

			if userRole == allowedRole {

				allowed = true

				break

			}

		}

		if !allowed {

			c.JSON(
				http.StatusForbidden,
				gin.H{
					"error": "Access denied",
				},
			)

			c.Abort()

			return

		}

		c.Next()

	}

}
