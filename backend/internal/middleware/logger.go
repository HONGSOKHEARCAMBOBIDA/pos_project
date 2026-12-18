package middleware

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"scaffold/internal/response"
)

// Logger prints one line per request: method, path, status, duration, client IP.
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Printf("%s %s -> %d (%s) from %s",
			c.Request.Method, c.Request.URL.Path, c.Writer.Status(),
			time.Since(start).Round(time.Microsecond), c.ClientIP())
	}
}

// Recovery turns a panic inside a handler into a clean 500 JSON error
// instead of crashing the server. Gin logs the stack trace for us.
func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, _ any) {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Something went wrong on the server")
	})
}
