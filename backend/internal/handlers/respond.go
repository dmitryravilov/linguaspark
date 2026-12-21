package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func pathID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid id"})
		return 0, false
	}

	return id, true
}

func serverError(c *gin.Context, err error) {
	log.Printf("request failed: %v", err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "Something went wrong"})
}

const (
	maxNameLen        = 120
	maxTextLen        = 500
	maxExampleLen     = 1000
	maxAssociationLen = 500
)

func requireText(value string) (string, bool) {
	trimmed := strings.TrimSpace(value)
	return trimmed, trimmed != ""
}

func requireBoundedText(value string, max int) (string, bool) {
	trimmed, ok := requireText(value)
	if !ok || len(trimmed) > max {
		return trimmed, false
	}
	return trimmed, true
}

func boundedOptional(value string, max int) (string, bool) {
	trimmed := strings.TrimSpace(value)
	if len(trimmed) > max {
		return trimmed, false
	}
	return trimmed, true
}

func deckExists(db *sql.DB, id int) (bool, error) {
	var one int
	err := db.QueryRow("SELECT 1 FROM decks WHERE id = ?", id).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return true, nil
}

func rowsAffected(result sql.Result) int64 {
	count, err := result.RowsAffected()
	if err != nil {
		return 0
	}

	return count
}
