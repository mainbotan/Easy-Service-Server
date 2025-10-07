package main

import (
	"log"
	"server/internal/reviews"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Тестовый маршрут для проверки
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	// Группировка API
	api := r.Group("/api/v1")
	{
		reviewsGroup := api.Group("/reviews")
		{
			reviewsGroup.GET("", reviews.GetReviews)
		}
	}

	log.Println("🚀 Сервер запущен на http://localhost:8080")
	log.Println("📌 Тестовые маршруты:")
	log.Println("   http://localhost:8080/ping")
	log.Println("   http://localhost:8080/api/v1/reviews")
	
	r.Run(":8080")
}