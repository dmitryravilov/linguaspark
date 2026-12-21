package database

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := Open("file:" + filepath.Join(t.TempDir(), "linguaspark.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Close()
	})
	if err := CreateTables(db); err != nil {
		t.Fatal(err)
	}

	return db
}

func TestDeletingADeckRemovesItsWords(t *testing.T) {
	db := openTestDB(t)

	result, err := db.Exec(`INSERT INTO decks (name) VALUES ('Spanish')`)
	if err != nil {
		t.Fatal(err)
	}
	deckID, _ := result.LastInsertId()

	result, err = db.Exec(
		`INSERT INTO words (deck_id, word, translation) VALUES (?, 'hola', 'hello')`,
		deckID,
	)
	if err != nil {
		t.Fatal(err)
	}
	wordID, _ := result.LastInsertId()

	if _, err := db.Exec(
		`INSERT INTO associations (word_id, type, value) VALUES (?, 'emoji', '👋')`,
		wordID,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(`DELETE FROM decks WHERE id = ?`, deckID); err != nil {
		t.Fatal(err)
	}

	var words, associations int
	if err := db.QueryRow(`SELECT COUNT(*) FROM words`).Scan(&words); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM associations`).Scan(&associations); err != nil {
		t.Fatal(err)
	}
	if words != 0 || associations != 0 {
		t.Fatalf("words=%d associations=%d", words, associations)
	}
}

func TestCreateTablesCollapsesDuplicateStreaks(t *testing.T) {
	db := openTestDB(t)

	if _, err := db.Exec(`DROP INDEX IF EXISTS idx_streaks_user_id`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(
		`INSERT INTO streaks (user_id, current_streak) VALUES ('default', 3), ('default', 9)`,
	); err != nil {
		t.Fatal(err)
	}

	if err := CreateTables(db); err != nil {
		t.Fatal(err)
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM streaks WHERE user_id = 'default'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("streak rows = %d", count)
	}
}
