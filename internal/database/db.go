package database

import (
	"log"
	"time"

	_ "github.com/lib/pq"
	"github.com/jmoiron/sqlx"
)

func Connect() *sqlx.DB {
	// PostgreSQL connection string
	dsn := "host=postgres port=5432 user=admin password=password dbname=reviews sslmode=disable"
	
	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Fatal("Database ping failed:", err)
	}

	log.Println("✅ Connected to PostgreSQL database")
	return db
}