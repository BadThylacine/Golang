package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// HomeHandler handles home page requests.
type HomeHandler struct{}

// NewHomeHandler creates a new home handler.
func NewHomeHandler() *HomeHandler {
	return &HomeHandler{}
}

// GetMainPage responds with a welcome message.
func (h *HomeHandler) GetMainPage(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Welcome to the Albums API",
		"version": "1.0.0",
	})
}
