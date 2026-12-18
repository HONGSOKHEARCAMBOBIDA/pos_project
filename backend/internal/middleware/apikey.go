package middleware

import (
	"crypto/subtle"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"scaffold/internal/response"
)

// APIKeyAuth rejects requests that do not send the correct x-api-key header.
func APIKeyAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.GetHeader("x-api-key")

		if key == "" {
			log.Printf("api key missing")
			response.Error(c, http.StatusUnauthorized, "API_KEY_MISSING", "API key missing")
			return
		}

		if subtle.ConstantTimeCompare([]byte(key), []byte(secret)) != 1 {
			log.Printf("api key invalid")
			response.Error(c, http.StatusUnauthorized, "API_KEY_INVALID", "Invalid API key")
			return
		}

		c.Next()
	}
}
