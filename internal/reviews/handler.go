// handler.go
package reviews

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)


// GET /api/v1/reviews
func GetReviews(c *gin.Context) {
	// Парсим параметры
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	// Валидация
	if limit > 100 {
		limit = 100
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