package handlers

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"linguaspark/internal/models"
)

func GetWords(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		deckID, ok := pathID(c)
		if !ok {
			return
		}
		exists, err := deckExists(db, deckID)
		if err != nil {
			serverError(c, err)
			return
		}
		if !exists {
			c.JSON(http.StatusNotFound, gin.H{"error": "Deck not found"})
			return
		}

		rows, err := db.Query(
			"SELECT id, deck_id, word, translation, COALESCE(example, ''), created_at FROM words WHERE deck_id = ? ORDER BY created_at DESC",
			deckID,
		)
		if err != nil {
			serverError(c, err)
			return
		}
		defer rows.Close()

		words := make([]models.Word, 0)
		for rows.Next() {
			var word models.Word
			if err := rows.Scan(&word.ID, &word.DeckID, &word.Word, &word.Translation, &word.Example, &word.CreatedAt); err != nil {
				serverError(c, err)
				return
			}
			word.Associations = make([]models.Association, 0)
			words = append(words, word)
		}
		if err := rows.Err(); err != nil {
			serverError(c, err)
			return
		}

		if err := attachAssociations(db, words); err != nil {
			serverError(c, err)
			return
		}

		c.JSON(http.StatusOK, words)
	}
}

func attachAssociations(db *sql.DB, words []models.Word) error {
	if len(words) == 0 {
		return nil
	}

	index := make(map[int]int, len(words))
	args := make([]any, len(words))
	placeholders := make([]byte, 0, len(words)*2)
	for i, word := range words {
		if i > 0 {
			placeholders = append(placeholders, ',')
		}
		placeholders = append(placeholders, '?')
		args[i] = word.ID
		index[word.ID] = i
	}

	query := "SELECT id, word_id, type, value, created_at FROM associations WHERE word_id IN (" + string(placeholders) + ")"
	rows, err := db.Query(query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var assoc models.Association
		if err := rows.Scan(&assoc.ID, &assoc.WordID, &assoc.Type, &assoc.Value, &assoc.CreatedAt); err != nil {
			return err
		}
		if at, ok := index[assoc.WordID]; ok {
			words[at].Associations = append(words[at].Associations, assoc)
		}
	}

	return rows.Err()
}

func CreateWord(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		deckID, ok := pathID(c)
		if !ok {
			return
		}
		exists, err := deckExists(db, deckID)
		if err != nil {
			serverError(c, err)
			return
		}
		if !exists {
			c.JSON(http.StatusNotFound, gin.H{"error": "Deck not found"})
			return
		}

		var word models.Word
		if err := c.ShouldBindJSON(&word); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid word"})
			return
		}
		text, ok := requireBoundedText(word.Word, maxTextLen)
		translation, translationOK := requireBoundedText(word.Translation, maxTextLen)
		example, exampleOK := boundedOptional(word.Example, maxExampleLen)
		if !ok || !translationOK {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Word and translation are required"})
			return
		}
		if !exampleOK {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Example is too long"})
			return
		}
		word.Word = text
		word.Translation = translation
		word.Example = example

		result, err := db.Exec(
			"INSERT INTO words (deck_id, word, translation, example) VALUES (?, ?, ?, ?)",
			deckID, word.Word, word.Translation, word.Example,
		)
		if err != nil {
			serverError(c, err)
			return
		}

		id, _ := result.LastInsertId()
		word.ID = int(id)
		word.DeckID = deckID
		word.Associations = make([]models.Association, 0)

		c.JSON(http.StatusCreated, word)
	}
}

func UpdateWord(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := pathID(c)
		if !ok {
			return
		}

		var word models.Word
		if err := c.ShouldBindJSON(&word); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid word"})
			return
		}
		text, ok := requireBoundedText(word.Word, maxTextLen)
		translation, translationOK := requireBoundedText(word.Translation, maxTextLen)
		example, exampleOK := boundedOptional(word.Example, maxExampleLen)
		if !ok || !translationOK {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Word and translation are required"})
			return
		}
		if !exampleOK {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Example is too long"})
			return
		}

		result, err := db.Exec(
			"UPDATE words SET word = ?, translation = ?, example = ? WHERE id = ?",
			text, translation, example, id,
		)
		if err != nil {
			serverError(c, err)
			return
		}
		if rowsAffected(result) == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Word not found"})
			return
		}

		word.ID = id
		word.Word = text
		word.Translation = translation
		word.Example = example
		c.JSON(http.StatusOK, word)
	}
}

func DeleteWord(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := pathID(c)
		if !ok {
			return
		}

		result, err := db.Exec("DELETE FROM words WHERE id = ?", id)
		if err != nil {
			serverError(c, err)
			return
		}
		if rowsAffected(result) == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Word not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Word deleted successfully"})
	}
}
