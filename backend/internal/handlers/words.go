package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"linguaspark/internal/models"
)

func GetWords(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		deckID, _ := strconv.Atoi(c.Param("id"))

		rows, err := db.Query(
			"SELECT id, deck_id, word, translation, example, created_at FROM words WHERE deck_id = ? ORDER BY created_at DESC",
			deckID,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var words []models.Word
		for rows.Next() {
			var word models.Word
			err := rows.Scan(&word.ID, &word.DeckID, &word.Word, &word.Translation, &word.Example, &word.CreatedAt)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			// Get associations for this word
			assocRows, _ := db.Query(
				"SELECT id, word_id, type, value, created_at FROM associations WHERE word_id = ?",
				word.ID,
			)
			for assocRows.Next() {
				var assoc models.Association
				assocRows.Scan(&assoc.ID, &assoc.WordID, &assoc.Type, &assoc.Value, &assoc.CreatedAt)
				word.Associations = append(word.Associations, assoc)
			}
			assocRows.Close()

			words = append(words, word)
		}

		c.JSON(http.StatusOK, words)
	}
}

func CreateWord(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		deckID, _ := strconv.Atoi(c.Param("id"))

		var word models.Word
		if err := c.ShouldBindJSON(&word); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		result, err := db.Exec(
			"INSERT INTO words (deck_id, word, translation, example) VALUES (?, ?, ?, ?)",
			deckID, word.Word, word.Translation, word.Example,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		id, _ := result.LastInsertId()
		word.ID = int(id)
		word.DeckID = deckID

		c.JSON(http.StatusCreated, word)
	}
}

func UpdateWord(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, _ := strconv.Atoi(c.Param("id"))

		var word models.Word
		if err := c.ShouldBindJSON(&word); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		_, err := db.Exec(
			"UPDATE words SET word = ?, translation = ?, example = ? WHERE id = ?",
			word.Word, word.Translation, word.Example, id,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		word.ID = id
		c.JSON(http.StatusOK, word)
	}
}

func DeleteWord(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, _ := strconv.Atoi(c.Param("id"))

		_, err := db.Exec("DELETE FROM words WHERE id = ?", id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Word deleted successfully"})
	}
}

