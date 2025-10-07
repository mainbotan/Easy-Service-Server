package reviews

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Сущность отзыва
type Review struct {
	ID       int    `json:"id"`
	UserName string `json:"user_name"` 
	Rating   int    `json:"rating"`
	Comment  string `json:"comment"`
}

// Мок-данные
var mockReviews = []Review{
	{ID: 1, UserName: "Вася", Rating: 5, Comment: "Отличный сервис!"},
	{ID: 2, UserName: "Петя", Rating: 4, Comment: "Нормально, но есть куда расти"},
	{ID: 3, UserName: "Маша", Rating: 3, Comment: "Средненько"},
	{ID: 4, UserName: "Коля", Rating: 5, Comment: "Супер!"},
	{ID: 5, UserName: "Оля", Rating: 2, Comment: "Не очень"},
}

// GET /api/v1/reviews
func GetReviews(c *gin.Context) {
	// Парсим параметры
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	// Валидация
	if limit > 50 {
		limit = 50
	}
	if limit < 1 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}

	// Пагинация
	end := offset + limit
	if end > len(mockReviews) {
		end = len(mockReviews)
	}

	if offset >= len(mockReviews) {
		c.JSON(http.StatusOK, gin.H{
			"data": []Review{},
			"meta": gin.H{
				"total":  len(mockReviews),
				"limit":  limit,
				"offset": offset,
			},
		})
		return
	}

	paginatedReviews := mockReviews[offset:end]

	c.JSON(http.StatusOK, gin.H{
		"data": paginatedReviews,
		"meta": gin.H{
			"total":  len(mockReviews),
			"limit":  limit,
			"offset": offset,
		},
	})
}