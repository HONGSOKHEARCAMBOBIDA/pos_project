// Package handler holds HTTP handlers.
// A handler reads the request, calls a service, and writes the response.
package handler

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"scaffold/internal/response"
)

// HealthHandler reports whether the API and the database are working.
type HealthHandler struct {
	db *gorm.DB
}

// NewHealthHandler creates a HealthHandler.
func NewHealthHandler(db *gorm.DB) *HealthHandler {
	return &HealthHandler{db: db}
}

type healthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Time     string `json:"time"`
}

// Check handles GET /api/v1/health.
func (h *HealthHandler) Check(c *gin.Context) {
	dbStatus := "up"

	sqlDB, err := h.db.DB()
	if err == nil {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		err = sqlDB.PingContext(ctx) // same check as sqlDB.Ping(), but with a timeout
	}
	if err != nil {
		dbStatus = "down"
	}

	response.Success(c, healthResponse{
		Status:   "ok",
		Database: dbStatus,
		Time:     time.Now().Format(time.RFC3339),
	})
}
