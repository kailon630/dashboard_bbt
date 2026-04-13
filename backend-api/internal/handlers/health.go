package handlers

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

// HealthHandler handler para health check
type HealthHandler struct{}

// NewHealthHandler cria novo HealthHandler
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// Check verifica saúde da API
func (h *HealthHandler) Check(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Dashboard API is running",
		"version": "1.0.0",
	})
}
