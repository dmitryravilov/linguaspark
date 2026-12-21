package handlers

import (
	"database/sql"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"linguaspark/internal/models"
)

func CreateAssociation(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var assoc models.Association
		if err := c.ShouldBindJSON(&assoc); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid association"})
			return
		}
		kind, kindOK := requireText(assoc.Type)
		value, valueOK := requireBoundedText(assoc.Value, maxAssociationLen)
		if assoc.WordID < 1 || !kindOK || !valueOK {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Word, type, and value are required"})
			return
		}
		if !validAssociation(kind, value) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid association"})
			return
		}

		var wordID int
		err := db.QueryRow("SELECT id FROM words WHERE id = ?", assoc.WordID).Scan(&wordID)
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Word not found"})
			return
		}
		if err != nil {
			serverError(c, err)
			return
		}

		result, err := db.Exec(
			"INSERT INTO associations (word_id, type, value) VALUES (?, ?, ?)",
			assoc.WordID, kind, value,
		)
		if err != nil {
			serverError(c, err)
			return
		}

		id, _ := result.LastInsertId()
		assoc.ID = int(id)
		assoc.Type = kind
		assoc.Value = value

		c.JSON(http.StatusCreated, assoc)
	}
}

func GetAssociations(db *sql.DB) gin.HandlerFunc {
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

		rows, err := db.Query(`
			SELECT a.id, a.word_id, a.type, a.value, a.created_at
			FROM associations a
			JOIN words w ON a.word_id = w.id
			WHERE w.deck_id = ?
			ORDER BY a.created_at DESC
		`, deckID)
		if err != nil {
			serverError(c, err)
			return
		}
		defer rows.Close()

		associations := make([]models.Association, 0)
		for rows.Next() {
			var assoc models.Association
			if err := rows.Scan(&assoc.ID, &assoc.WordID, &assoc.Type, &assoc.Value, &assoc.CreatedAt); err != nil {
				serverError(c, err)
				return
			}
			associations = append(associations, assoc)
		}
		if err := rows.Err(); err != nil {
			serverError(c, err)
			return
		}

		c.JSON(http.StatusOK, associations)
	}
}

func DeleteAssociation(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := pathID(c)
		if !ok {
			return
		}

		result, err := db.Exec("DELETE FROM associations WHERE id = ?", id)
		if err != nil {
			serverError(c, err)
			return
		}
		if rowsAffected(result) == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Association not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Association deleted successfully"})
	}
}

func validAssociation(kind, value string) bool {
	switch kind {
	case "emoji", "related":
		return true
	case "image":
		parsed, err := url.Parse(value)
		if err != nil || parsed.Host == "" {
			return false
		}
		scheme := strings.ToLower(parsed.Scheme)
		return scheme == "http" || scheme == "https"
	default:
		return false
	}
}
