package handlers

import (
	"math/rand"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"linguaspark/internal/database"
)

func TestMultipleChoiceStopsWhenTranslationsRepeat(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	options := multipleChoice("hola", []string{"hola", "hola", "hola"}, rng)

	if len(options) != 1 || options[0] != "hola" {
		t.Fatalf("expected only the correct answer, got %#v", options)
	}
}

func TestMultipleChoiceUsesDistinctDistractors(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	options := multipleChoice("hola", []string{"hola", "bonjour", "ciao", "hallo", "hola"}, rng)

	if len(options) != 4 {
		t.Fatalf("expected 4 options, got %#v", options)
	}
	seen := map[string]int{}
	foundCorrect := false
	for _, option := range options {
		seen[option]++
		if option == "hola" {
			foundCorrect = true
		}
	}
	if !foundCorrect {
		t.Fatal("correct answer missing")
	}
	for option, count := range seen {
		if count != 1 {
			t.Fatalf("duplicate option %q", option)
		}
	}
}

func TestFlashcardsTolerateANullExample(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db, err := database.Open("file:" + filepath.Join(t.TempDir(), "linguaspark.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Close()
	})
	if err := database.CreateTables(db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO decks (name, description) VALUES ('Spanish', NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO words (deck_id, word, translation, example) VALUES (1, 'hola', 'hello', NULL)`); err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.GET("/api/decks/:id/flashcards", GetFlashcards(db))
	router.GET("/api/decks", GetDecks(db))

	cards := httptest.NewRecorder()
	router.ServeHTTP(cards, httptest.NewRequest(http.MethodGet, "/api/decks/1/flashcards", nil))
	if cards.Code != http.StatusOK || !strings.Contains(cards.Body.String(), "hola") {
		t.Fatalf("flashcards %d: %s", cards.Code, cards.Body.String())
	}

	decks := httptest.NewRecorder()
	router.ServeHTTP(decks, httptest.NewRequest(http.MethodGet, "/api/decks", nil))
	if decks.Code != http.StatusOK || !strings.Contains(decks.Body.String(), "Spanish") {
		t.Fatalf("decks %d: %s", decks.Code, decks.Body.String())
	}
}

func TestCalendarDayKeepsDatePrefix(t *testing.T) {
	if got := calendarDay("2026-12-19T00:00:00Z"); got != "2026-12-19" {
		t.Fatalf("got %q", got)
	}
}
