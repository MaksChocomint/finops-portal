package middleware

import (
	"net/http"
	"strings"

	"finops-portal/api/internal/domain"

	"github.com/gin-gonic/gin"
)

type tokenParser interface {
	ParseToken(token string) (domain.AuthClaims, error)
}

func Auth(tokens tokenParser) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
			return
		}

		token := strings.TrimPrefix(header, "Bearer ")
		claims, err := tokens.ParseToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}

		c.Set("userId", claims.UserID)
		c.Set("role", claims.Role)
		c.Set("email", claims.Email)
		c.Set("fullName", claims.FullName)
		c.Next()
	}
}
