package handlers

import (
	"database/sql"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"linguaspark/internal/models"
)

func GetQuiz(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		deckID, _ := strconv.Atoi(c.Param("id"))
		limit := 10 // Default quiz size

		// Get all words from the deck
		rows, err := db.Query(
			"SELECT id, word, translation FROM words WHERE deck_id = ?",
			deckID,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var allWords []models.QuizQuestion
		for rows.Next() {
			var q models.QuizQuestion
			if err := rows.Scan(&q.WordID, &q.Word, &q.Translation); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			allWords = append(allWords, q)
		}
		if err := rows.Err(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if len(allWords) < 4 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Not enough words to generate quiz"})
			return
		}

		// Randomize and limit
		rand.Seed(time.Now().UnixNano())
		rand.Shuffle(len(allWords), func(i, j int) {
			allWords[i], allWords[j] = allWords[j], allWords[i]
		})

		if len(allWords) > limit {
			allWords = allWords[:limit]
		}

		// Generate multiple choice options for each question
		for i := range allWords {
			allWords[i].CorrectAnswer = allWords[i].Translation
			allWords[i].Options = []string{allWords[i].Translation}

			// Add 3 random wrong answers
			for len(allWords[i].Options) < 4 {
				randomWord := allWords[rand.Intn(len(allWords))]
				if randomWord.Translation != allWords[i].Translation {
					// Check if already in options
					exists := false
					for _, opt := range allWords[i].Options {
						if opt == randomWord.Translation {
							exists = true
							break
						}
					}
					if !exists {
						allWords[i].Options = append(allWords[i].Options, randomWord.Translation)
					}
				}
			}

			// Shuffle options
			rand.Shuffle(len(allWords[i].Options), func(a, b int) {
				allWords[i].Options[a], allWords[i].Options[b] = allWords[i].Options[b], allWords[i].Options[a]
			})
		}

		c.JSON(http.StatusOK, allWords)
	}
}

func GetFlashcards(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		deckID, _ := strconv.Atoi(c.Param("id"))

		rows, err := db.Query(
			"SELECT id, word, translation, example FROM words WHERE deck_id = ?",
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
			rows.Scan(&word.ID, &word.Word, &word.Translation, &word.Example)
			words = append(words, word)
		}

		// Randomize order
		rand.Seed(time.Now().UnixNano())
		rand.Shuffle(len(words), func(i, j int) {
			words[i], words[j] = words[j], words[i]
		})

		c.JSON(http.StatusOK, words)
	}
}
