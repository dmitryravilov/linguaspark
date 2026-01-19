package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"linguaspark/internal/models"
)

func CreateAssociation(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var assoc models.Association
		if err := c.ShouldBindJSON(&assoc); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		result, err := db.Exec(
			"INSERT INTO associations (word_id, type, value) VALUES (?, ?, ?)",
			assoc.WordID, assoc.Type, assoc.Value,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		id, _ := result.LastInsertId()
		assoc.ID = int(id)

		c.JSON(http.StatusCreated, assoc)
	}
}

func GetAssociations(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		deckID, _ := strconv.Atoi(c.Param("id"))

		rows, err := db.Query(`
			SELECT a.id, a.word_id, a.type, a.value, a.created_at
			FROM associations a
			JOIN words w ON a.word_id = w.id
			WHERE w.deck_id = ?
			ORDER BY a.created_at DESC
		`, deckID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var associations []models.Association
		for rows.Next() {
			var assoc models.Association
			rows.Scan(&assoc.ID, &assoc.WordID, &assoc.Type, &assoc.Value, &assoc.CreatedAt)
			associations = append(associations, assoc)
		}

		c.JSON(http.StatusOK, associations)
	}
}

func DeleteAssociation(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, _ := strconv.Atoi(c.Param("id"))

		_, err := db.Exec("DELETE FROM associations WHERE id = ?", id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Association deleted successfully"})
	}
}

