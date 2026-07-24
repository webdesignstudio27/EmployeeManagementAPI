package middleware

import (
	"EmployeeManagementAPI/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc {

	return func(c *gin.Context) {

		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {

			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization header missing",
			})

			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(
			authHeader,
			"Bearer ",
		)

		token, err := utils.ValidateToken(tokenString)

		if err != nil || token == nil || !token.Valid {

			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or expired token",
			})

			c.Abort()
			return

		}

		claims, ok := token.Claims.(jwt.MapClaims)

		if !ok {

			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid token claims",
			})

			c.Abort()
			return

		}

		// Store JWT values

		userID, ok := claims["user_id"].(float64)

		if !ok {

			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "User ID missing in token",
			})

			c.Abort()
			return
		}

		role, ok := claims["role"].(string)

		if !ok {

			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Role missing in token",
			})

			c.Abort()
			return
		}

		c.Set(
			"user_id",
			uint(userID),
		)

		c.Set(
			"role",
			role,
		)

		c.Next()

	}

}
