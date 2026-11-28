package main

import (
	"log"
	"start-speek/config"
	"start-speek/controllers"
	"start-speek/db"
	"start-speek/models"
	"start-speek/routes"
	"start-speek/services"

	"github.com/gin-gonic/gin"
)

func main() {
	db.Connect()
	db.InitRedis()

	cfg := config.Load()

	memory := services.NewInMemoryChatMemory(cfg.MemoryMaxMessage)

	ollamaSVC, err := services.NewOllamaService(cfg, memory)

	if err != nil {
		log.Fatalf("failed to create ollama service: %v", err)
	}

	chatController := controllers.NewChatController(ollamaSVC)

	db.DB.AutoMigrate(&models.User{})

	server := gin.Default()

	routes.RegisterRouter(server, chatController)
	server.Run(":8080")
}
