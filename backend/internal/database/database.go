package database

import (
	"database/sql"
	"log"
	"os"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

func InitDB() (*sql.DB, error) {
	dsn := strings.TrimSpace(os.Getenv("LINGUASPARK_DB"))
	if dsn == "" {
		dsn = "file:linguaspark.db?_fk=1&_busy_timeout=5000"
	}

	db, err := Open(dsn)
	if err != nil {
		return nil, err
	}

	log.Println("Database connection established")
	return db, nil
}

// Open keeps a single connection so the foreign-key pragma applies to every statement.
func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(`PRAGMA busy_timeout = 5000`); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func CreateTables(db *sql.DB) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS decks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			description TEXT,
			language TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,

		`CREATE TABLE IF NOT EXISTS words (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			deck_id INTEGER NOT NULL,
			word TEXT NOT NULL,
			translation TEXT NOT NULL,
			example TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (deck_id) REFERENCES decks(id) ON DELETE CASCADE
		)`,

		`CREATE TABLE IF NOT EXISTS associations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			word_id INTEGER NOT NULL,
			type TEXT NOT NULL,
			value TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (word_id) REFERENCES words(id) ON DELETE CASCADE
		)`,

		`CREATE TABLE IF NOT EXISTS streaks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id TEXT DEFAULT 'default',
			current_streak INTEGER DEFAULT 0,
			longest_streak INTEGER DEFAULT 0,
			last_practice_date DATE,
			total_practice_days INTEGER DEFAULT 0
		)`,

		`CREATE INDEX IF NOT EXISTS idx_words_deck_id ON words(deck_id)`,
		`CREATE INDEX IF NOT EXISTS idx_associations_word_id ON associations(word_id)`,
		`DELETE FROM streaks WHERE id NOT IN (SELECT MIN(id) FROM streaks GROUP BY user_id)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_streaks_user_id ON streaks(user_id)`,
	}

	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return err
		}
	}

	log.Println("Database tables created successfully")
	return nil
}
