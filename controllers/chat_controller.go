package controllers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"start-speek/db"
	"start-speek/models"
	"start-speek/services"
	"strings"

	"github.com/gin-gonic/gin"
)

type ChatInput struct {
	Message string `json:"message" binding:"required,max=1000"`
}

type ChatController struct {
	ollama *services.OllamaService
}

func NewChatController(ollama *services.OllamaService) *ChatController {
	return &ChatController{ollama: ollama}
}

func (h *ChatController) Chat(c *gin.Context) {
	userId := c.GetUint("user_id")

	var input ChatInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
	}

	message := strings.TrimSpace(input.Message)

	if message == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "message cannot be empty",
		})
	}

	var user models.User

	if err := db.DB.First(&user, userId).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "User not found",
		})
	}

	replay, err := h.ollama.Chat(
		c.Request.Context(),
		userId,
		user.Name,
		message,
	)

	if err != nil {
		log.Printf("chat error (user %d): %v", user.ID, err)

		if errors.Is(err, context.DeadlineExceeded) {
			c.JSON(http.StatusGatewayTimeout, gin.H{"error": "The AI took too long to answer. Try again."})
			return
		}

		c.JSON(http.StatusBadGateway, gin.H{
			"error": "AI service is unavailable right now.",
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"replay": replay,
	})
}

func (h *ChatController) ClearHistory(c *gin.Context) {
	userId := c.GetUint("user_id")

	if err := h.ollama.ClearHistory(c.Request.Context(), userId); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to clear history",
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Chat history cleared!",
	})
}
