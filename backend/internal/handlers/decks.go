package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"linguaspark/internal/models"
)

func GetDecks(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.Query(`
			SELECT d.id, d.name, d.description, d.language, d.created_at, d.updated_at,
			       COUNT(w.id) as word_count
			FROM decks d
			LEFT JOIN words w ON d.id = w.deck_id
			GROUP BY d.id
			ORDER BY d.updated_at DESC
		`)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var decks []models.Deck
		for rows.Next() {
			var deck models.Deck
			err := rows.Scan(&deck.ID, &deck.Name, &deck.Description, &deck.Language,
				&deck.CreatedAt, &deck.UpdatedAt, &deck.WordCount)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			decks = append(decks, deck)
		}

		c.JSON(http.StatusOK, decks)
	}
}

func CreateDeck(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var deck models.Deck
		if err := c.ShouldBindJSON(&deck); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		result, err := db.Exec(
			"INSERT INTO decks (name, description, language) VALUES (?, ?, ?)",
			deck.Name, deck.Description, deck.Language,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		id, _ := result.LastInsertId()
		deck.ID = int(id)

		c.JSON(http.StatusCreated, deck)
	}
}

func GetDeck(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, _ := strconv.Atoi(c.Param("id"))

		var deck models.Deck
		err := db.QueryRow(
			"SELECT id, name, description, language, created_at, updated_at FROM decks WHERE id = ?",
			id,
		).Scan(&deck.ID, &deck.Name, &deck.Description, &deck.Language, &deck.CreatedAt, &deck.UpdatedAt)

		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Deck not found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, deck)
	}
}

func UpdateDeck(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, _ := strconv.Atoi(c.Param("id"))

		var deck models.Deck
		if err := c.ShouldBindJSON(&deck); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		_, err := db.Exec(
			"UPDATE decks SET name = ?, description = ?, language = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
			deck.Name, deck.Description, deck.Language, id,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		deck.ID = id
		c.JSON(http.StatusOK, deck)
	}
}

func DeleteDeck(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, _ := strconv.Atoi(c.Param("id"))

		_, err := db.Exec("DELETE FROM decks WHERE id = ?", id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Deck deleted successfully"})
	}
}

