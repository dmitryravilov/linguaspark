package handlers

import (
	"database/sql"
	"math/rand"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"linguaspark/internal/models"
)

func GetQuiz(db *sql.DB) gin.HandlerFunc {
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
		limit := 10 // Default quiz size

		// Get all words from the deck
		rows, err := db.Query(
			"SELECT id, word, translation FROM words WHERE deck_id = ?",
			deckID,
		)
		if err != nil {
			serverError(c, err)
			return
		}
		defer rows.Close()

		allWords := make([]models.QuizQuestion, 0)
		for rows.Next() {
			var q models.QuizQuestion
			if err := rows.Scan(&q.WordID, &q.Word, &q.Translation); err != nil {
				serverError(c, err)
				return
			}
			allWords = append(allWords, q)
		}
		if err := rows.Err(); err != nil {
			serverError(c, err)
			return
		}

		if len(allWords) < 4 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Not enough words to generate quiz"})
			return
		}

		pool := make([]string, len(allWords))
		for i, question := range allWords {
			pool[i] = question.Translation
		}

		rng := rand.New(rand.NewSource(time.Now().UnixNano()))
		rng.Shuffle(len(allWords), func(i, j int) {
			allWords[i], allWords[j] = allWords[j], allWords[i]
		})

		if len(allWords) > limit {
			allWords = allWords[:limit]
		}

		for i := range allWords {
			allWords[i].CorrectAnswer = allWords[i].Translation
			allWords[i].Options = multipleChoice(allWords[i].Translation, pool, rng)
		}

		c.JSON(http.StatusOK, allWords)
	}
}

// multipleChoice returns the correct translation plus up to three other
// translations. It stops when the pool has no further distinct answers,
// so a deck of synonyms cannot spin forever.
func multipleChoice(correct string, pool []string, rng *rand.Rand) []string {
	options := []string{correct}
	seen := map[string]struct{}{correct: {}}
	order := append([]string(nil), pool...)
	rng.Shuffle(len(order), func(i, j int) {
		order[i], order[j] = order[j], order[i]
	})
	for _, candidate := range order {
		if _, ok := seen[candidate]; ok {
			continue
		}
		seen[candidate] = struct{}{}
		options = append(options, candidate)
		if len(options) == 4 {
			break
		}
	}
	rng.Shuffle(len(options), func(i, j int) {
		options[i], options[j] = options[j], options[i]
	})

	return options
}

func GetFlashcards(db *sql.DB) gin.HandlerFunc {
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
			"SELECT id, word, translation, COALESCE(example, '') FROM words WHERE deck_id = ?",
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
			if err := rows.Scan(&word.ID, &word.Word, &word.Translation, &word.Example); err != nil {
				serverError(c, err)
				return
			}
			words = append(words, word)
		}
		if err := rows.Err(); err != nil {
			serverError(c, err)
			return
		}

		rng := rand.New(rand.NewSource(time.Now().UnixNano()))
		rng.Shuffle(len(words), func(i, j int) {
			words[i], words[j] = words[j], words[i]
		})

		c.JSON(http.StatusOK, words)
	}
}
