package http

import (
	"mkp-backend-test/internal/apps/auth/application/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	LoginUsecase *usecase.LoginUsecase
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req usecase.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := h.LoginUsecase.Execute(req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "login successful",
		"token":   token,
	})
}
