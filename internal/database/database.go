package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDB(databaseURL string) error {
	var err error

	DB, err = sql.Open("postgres", databaseURL)
	if err != nil {
		return fmt.Errorf(" failed to connect database: %w", err)
	}

	err = DB.Ping()
	if err != nil {
		return fmt.Errorf(" failed to ping database: %w", err)
	}

	// Create tables
	err = createTables()
	if err != nil {
		return fmt.Errorf(" failed to create tables: %w", err)
	}

	log.Println(" Database connected successfully")
	return nil
}

func GetDB() *sql.DB {
	return DB
}

func createTables() error {

	userTableQuery := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		email VARCHAR(255) UNIQUE NOT NULL,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
		updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
	);`

	_, err := DB.Exec(userTableQuery)
	if err != nil {
		return fmt.Errorf(" failed to create users table: %w", err)
	}

	articleTableQuery := `
	CREATE TABLE IF NOT EXISTS articles (
		id SERIAL PRIMARY KEY,
		title VARCHAR(255) NOT NULL,
		content TEXT NOT NULL,
		user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
		updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
	);
	
	CREATE INDEX IF NOT EXISTS idx_articles_user_id ON articles(user_id);`

	_, err = DB.Exec(articleTableQuery)
	if err != nil {
		return fmt.Errorf(" failed to create articles table: %w", err)
	}

	commentTableQuery := `
	CREATE TABLE IF NOT EXISTS comments (
		id SERIAL PRIMARY KEY,
		content TEXT NOT NULL,
		user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
		article_id INTEGER REFERENCES articles(id) ON DELETE CASCADE,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
		updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
	);
	
	CREATE INDEX IF NOT EXISTS idx_comments_user_id ON comments(user_id);
	CREATE INDEX IF NOT EXISTS idx_comments_article_id ON comments(article_id);
	`

	_, err = DB.Exec(commentTableQuery)
	if err != nil {
		return fmt.Errorf(" failed to create comments table: %w", err)
	}

	log.Println(" Tables created successfully")
	return nil
}
