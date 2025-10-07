// entities.go
package reviews

import (
	"github.com/google/uuid"
)

// Структура для ответа на отзыв
type Answer struct {
	Text string `json:"text" db:"text"`
	Date string `json:"date" db:"date"`
}

// Структура изображения
type Image struct {
	Size180x135   string `json:"180x135"`
	Size256x192   string `json:"256x192"`
	Size640x480   string `json:"640x480"`
	Size1280x960  string `json:"1280x960"`
	OriginalSize  struct {
		Width  int `json:"width"`
		Height int `json:"height"`
	} `json:"originalSize"`
}

// Основная структура отзыва
type Review struct {
	ID         uuid.UUID `json:"id" db:"id"`
	Type       string    `json:"type" db:"type"`
	Status     string    `json:"status" db:"status"`
	Author     string    `json:"author" db:"author"`
	Rated      string    `json:"rated" db:"rated"`
	ItemTitle  string    `json:"item_title" db:"item_title"`
	StageTitle string    `json:"stage_title" db:"stage_title"`
	Text       string    `json:"text" db:"text"`
	Answered   *string   `json:"answered" db:"answered"`
	Answer     *string   `json:"answer" db:"answer"`
	Images     *string   `json:"images" db:"images"`
	Time       string    `json:"time" db:"time"`
}
