package handlers

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"linguaspark/internal/models"
)

func GetDecks(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.Query(`
			SELECT d.id, d.name, COALESCE(d.description, ''), COALESCE(d.language, ''), d.created_at, d.updated_at,
			       COUNT(w.id) as word_count
			FROM decks d
			LEFT JOIN words w ON d.id = w.deck_id
			GROUP BY d.id
			ORDER BY d.updated_at DESC
		`)
		if err != nil {
			serverError(c, err)
			return
		}
		defer rows.Close()

		decks := make([]models.Deck, 0)
		for rows.Next() {
			var deck models.Deck
			err := rows.Scan(&deck.ID, &deck.Name, &deck.Description, &deck.Language,
				&deck.CreatedAt, &deck.UpdatedAt, &deck.WordCount)
			if err != nil {
				serverError(c, err)
				return
			}
			decks = append(decks, deck)
		}
		if err := rows.Err(); err != nil {
			serverError(c, err)
			return
		}

		c.JSON(http.StatusOK, decks)
	}
}

func CreateDeck(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var deck models.Deck
		if err := c.ShouldBindJSON(&deck); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid deck"})
			return
		}
		name, ok := requireBoundedText(deck.Name, maxNameLen)
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Name is required"})
			return
		}
		description, descriptionOK := boundedOptional(deck.Description, maxTextLen)
		language, languageOK := boundedOptional(deck.Language, maxNameLen)
		if !descriptionOK || !languageOK {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Deck fields are too long"})
			return
		}
		deck.Name = name
		deck.Description = description
		deck.Language = language

		result, err := db.Exec(
			"INSERT INTO decks (name, description, language) VALUES (?, ?, ?)",
			deck.Name, deck.Description, deck.Language,
		)
		if err != nil {
			serverError(c, err)
			return
		}

		id, _ := result.LastInsertId()
		deck.ID = int(id)

		c.JSON(http.StatusCreated, deck)
	}
}

func GetDeck(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := pathID(c)
		if !ok {
			return
		}

		var deck models.Deck
		err := db.QueryRow(
			"SELECT id, name, COALESCE(description, ''), COALESCE(language, ''), created_at, updated_at FROM decks WHERE id = ?",
			id,
		).Scan(&deck.ID, &deck.Name, &deck.Description, &deck.Language, &deck.CreatedAt, &deck.UpdatedAt)

		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Deck not found"})
			return
		}
		if err != nil {
			serverError(c, err)
			return
		}

		c.JSON(http.StatusOK, deck)
	}
}

func UpdateDeck(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := pathID(c)
		if !ok {
			return
		}

		var deck models.Deck
		if err := c.ShouldBindJSON(&deck); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid deck"})
			return
		}
		name, ok := requireBoundedText(deck.Name, maxNameLen)
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Name is required"})
			return
		}
		description, descriptionOK := boundedOptional(deck.Description, maxTextLen)
		language, languageOK := boundedOptional(deck.Language, maxNameLen)
		if !descriptionOK || !languageOK {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Deck fields are too long"})
			return
		}
		deck.Name = name
		deck.Description = description
		deck.Language = language

		result, err := db.Exec(
			"UPDATE decks SET name = ?, description = ?, language = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
			deck.Name, deck.Description, deck.Language, id,
		)
		if err != nil {
			serverError(c, err)
			return
		}
		if rowsAffected(result) == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Deck not found"})
			return
		}

		deck.ID = id
		c.JSON(http.StatusOK, deck)
	}
}

func DeleteDeck(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := pathID(c)
		if !ok {
			return
		}

		result, err := db.Exec("DELETE FROM decks WHERE id = ?", id)
		if err != nil {
			serverError(c, err)
			return
		}
		if rowsAffected(result) == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Deck not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Deck deleted successfully"})
	}
}
