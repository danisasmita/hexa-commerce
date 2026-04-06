package middleware

import (
	"backend/pkg/security"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware memvalidasi JWT Token di header Authorization.
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header must be in 'Bearer {token}' format"})
			c.Abort()
			return
		}

		claims, err := security.ValidateToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		// Simpan claims ke context agar bisa dipakai di handler selanjutnya
		c.Set("user_id", claims["user_id"])
		c.Next()
	}
}
