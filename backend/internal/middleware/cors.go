// Package middleware holds Gin middleware: logging, panic recovery and CORS.
package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// CORS allows the browser app at allowedOrigin to call the API.
func CORS(allowedOrigin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && origin == allowedOrigin {
			h := c.Writer.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Vary", "Origin")
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Content-Type, Authorization,x-api-key")
			h.Set("Access-Control-Max-Age", "600")
		}

		// Browsers send an OPTIONS "preflight" request first; answer it right away.
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
