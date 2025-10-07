package main

import (
	"log"
	"server/internal/database"
	"server/internal/reviews"

	"github.com/gin-gonic/gin"
)

func main() {
	// Подключаемся к БД
	db := database.Connect()
	defer db.Close()

	// Создаем таблицы
	if err := database.CreateTables(db); err != nil {
		log.Fatal("Failed to create tables:", err)
	}

	// Инициализируем репозиторий
	reviewRepo := reviews.NewReviewRepository(db)

	r := gin.Default()

	api := r.Group("/api/v1") 
	{
		reviewsGroup := api.Group("/reviews")
		{
			reviewsGroup.GET("", func(c *gin.Context) {
				reviews.GetReviews(c, reviewRepo)
			})
		}
	}

	log.Println("🚀 Server running on :8080")
	log.Println("📊 Database: PostgreSQL")
	r.Run(":8080")
}