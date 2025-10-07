package database

import (
	"log"

	"github.com/jmoiron/sqlx"
)

func CreateTables(db *sqlx.DB) error {
	// Создаем таблицу отзывов
	query := `
	CREATE TABLE IF NOT EXISTS reviews (
		id VARCHAR(36) PRIMARY KEY,
		type VARCHAR(50) NOT NULL,
		status VARCHAR(50) NOT NULL,
		author VARCHAR(255) NOT NULL,
		rated VARCHAR(100),
		item_title VARCHAR(500),
		stage_title VARCHAR(500),
		text TEXT,
		answered VARCHAR(100),
		answer TEXT,
		images TEXT,
		time TIMESTAMP,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err := db.Exec(query)
	if err != nil {
		return err
	}

	log.Println("✅ Database tables created successfully")
	return nil
}