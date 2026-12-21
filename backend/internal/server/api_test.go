package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"linguaspark/internal/database"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

func newAPI(t *testing.T) http.Handler {
	t.Helper()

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

	return New(db)
}

func call(handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	request := httptest.NewRequest(method, path, reader)
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	return recorder
}

func TestEmptyDeckListIsAnArray(t *testing.T) {
	response := call(newAPI(t), http.MethodGet, "/api/decks", "")

	if response.Code != http.StatusOK {
		t.Fatalf("status %d: %s", response.Code, response.Body.String())
	}
	if strings.TrimSpace(response.Body.String()) != "[]" {
		t.Fatalf("body = %s", response.Body.String())
	}
}

func TestDeckRequiresANameAndMissingDeckIsNotFound(t *testing.T) {
	handler := newAPI(t)

	blank := call(handler, http.MethodPost, "/api/decks", `{"name":"   "}`)
	if blank.Code != http.StatusBadRequest {
		t.Fatalf("blank name status %d: %s", blank.Code, blank.Body.String())
	}

	missing := call(handler, http.MethodGet, "/api/decks/99", "")
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing deck status %d", missing.Code)
	}

	invalid := call(handler, http.MethodGet, "/api/decks/abc", "")
	if invalid.Code != http.StatusBadRequest {
		t.Fatalf("invalid id status %d", invalid.Code)
	}
	if strings.Contains(strings.ToLower(invalid.Body.String()), "sql") {
		t.Fatalf("client received a database error: %s", invalid.Body.String())
	}
}

func TestQuizBounds(t *testing.T) {
	handler := newAPI(t)
	deckID := createDeck(t, handler, "Spanish")

	for i := 0; i < 3; i++ {
		createWord(t, handler, deckID, "w", "hola")
	}
	short := call(handler, http.MethodGet, "/api/decks/"+deckID+"/quiz", "")
	if short.Code != http.StatusBadRequest {
		t.Fatalf("short deck status %d: %s", short.Code, short.Body.String())
	}

	createWord(t, handler, deckID, "enough", "hola")
	same := decodeQuiz(t, call(handler, http.MethodGet, "/api/decks/"+deckID+"/quiz", ""))
	if len(same) != 4 {
		t.Fatalf("questions = %d", len(same))
	}
	for _, question := range same {
		if len(question.Options) != 1 || question.Options[0] != "hola" || question.Correct != "hola" {
			t.Fatalf("repeated translations produced %#v", question)
		}
	}
}

func TestQuizUsesDistinctDistractors(t *testing.T) {
	handler := newAPI(t)
	deckID := createDeck(t, handler, "Greetings")
	words := [][2]string{
		{"hola", "hello"},
		{"bonjour", "good day"},
		{"ciao", "hi"},
		{"hallo", "hey"},
	}
	for _, pair := range words {
		createWord(t, handler, deckID, pair[0], pair[1])
	}

	questions := decodeQuiz(t, call(handler, http.MethodGet, "/api/decks/"+deckID+"/quiz", ""))
	if len(questions) != 4 {
		t.Fatalf("questions = %d", len(questions))
	}
	for _, question := range questions {
		if len(question.Options) != 4 {
			t.Fatalf("options = %#v", question.Options)
		}
		seen := map[string]int{}
		found := false
		for _, option := range question.Options {
			seen[option]++
			if option == question.Correct {
				found = true
			}
		}
		if !found {
			t.Fatalf("correct answer missing from %#v", question)
		}
		for option, count := range seen {
			if count != 1 {
				t.Fatalf("duplicate option %q in %#v", option, question.Options)
			}
		}
	}
}

func TestFlashcardsForAnEmptyDeckAreAnArray(t *testing.T) {
	handler := newAPI(t)
	deckID := createDeck(t, handler, "Empty")

	response := call(handler, http.MethodGet, "/api/decks/"+deckID+"/flashcards", "")
	if response.Code != http.StatusOK || strings.TrimSpace(response.Body.String()) != "[]" {
		t.Fatalf("status %d body %s", response.Code, response.Body.String())
	}

	missing := call(handler, http.MethodGet, "/api/decks/40/flashcards", "")
	if missing.Code != http.StatusNotFound {
		t.Fatalf("status %d", missing.Code)
	}
}

func TestAssociationRequiresAnExistingWord(t *testing.T) {
	response := call(newAPI(t), http.MethodPost, "/api/associations", `{"word_id":5,"type":"emoji","value":"👋"}`)
	if response.Code != http.StatusNotFound {
		t.Fatalf("status %d: %s", response.Code, response.Body.String())
	}
}

func TestAssociationRejectsUnknownTypesAndUnsafeImageURLs(t *testing.T) {
	handler := newAPI(t)
	deckID := createDeck(t, handler, "Assoc")
	createWord(t, handler, deckID, "hola", "hello")

	unknown := call(handler, http.MethodPost, "/api/associations", `{"word_id":1,"type":"script","value":"x"}`)
	if unknown.Code != http.StatusBadRequest {
		t.Fatalf("unknown type status %d: %s", unknown.Code, unknown.Body.String())
	}

	unsafe := call(handler, http.MethodPost, "/api/associations", `{"word_id":1,"type":"image","value":"javascript:alert(1)"}`)
	if unsafe.Code != http.StatusBadRequest {
		t.Fatalf("unsafe image status %d: %s", unsafe.Code, unsafe.Body.String())
	}
}

func TestOversizedJSONIsRejected(t *testing.T) {
	body := `{"name":"` + strings.Repeat("a", 40<<10) + `"}`
	response := call(newAPI(t), http.MethodPost, "/api/decks", body)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status %d: %s", response.Code, response.Body.String())
	}
}

func TestStreakCountsADayOnce(t *testing.T) {
	handler := newAPI(t)

	first := decodeStreak(t, call(handler, http.MethodPost, "/api/streak", ""))
	if first.UserID != "default" || first.Current != 1 || first.Total != 1 {
		t.Fatalf("first practice = %#v", first)
	}

	second := decodeStreak(t, call(handler, http.MethodPost, "/api/streak", ""))
	if second.Current != 1 || second.Total != 1 {
		t.Fatalf("same day changed the streak: %#v", second)
	}
}

type quizQuestion struct {
	Options []string `json:"options"`
	Correct string   `json:"correct_answer"`
}

type streakBody struct {
	UserID  string `json:"user_id"`
	Current int    `json:"current_streak"`
	Total   int    `json:"total_practice_days"`
}

func createDeck(t *testing.T, handler http.Handler, name string) string {
	t.Helper()
	response := call(handler, http.MethodPost, "/api/decks", `{"name":"`+name+`"}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("create deck %d: %s", response.Code, response.Body.String())
	}
	var deck struct {
		ID int `json:"id"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &deck); err != nil {
		t.Fatal(err)
	}

	return strconv.Itoa(deck.ID)
}

func createWord(t *testing.T, handler http.Handler, deckID, word, translation string) {
	t.Helper()
	body := `{"word":"` + word + `","translation":"` + translation + `"}`
	response := call(handler, http.MethodPost, "/api/decks/"+deckID+"/words", body)
	if response.Code != http.StatusCreated {
		t.Fatalf("create word %d: %s", response.Code, response.Body.String())
	}
}

func decodeQuiz(t *testing.T, response *httptest.ResponseRecorder) []quizQuestion {
	t.Helper()
	if response.Code != http.StatusOK {
		t.Fatalf("quiz %d: %s", response.Code, response.Body.String())
	}
	var questions []quizQuestion
	if err := json.Unmarshal(response.Body.Bytes(), &questions); err != nil {
		t.Fatal(err)
	}

	return questions
}

func decodeStreak(t *testing.T, response *httptest.ResponseRecorder) streakBody {
	t.Helper()
	if response.Code != http.StatusOK {
		t.Fatalf("streak %d: %s", response.Code, response.Body.String())
	}
	var streak streakBody
	if err := json.Unmarshal(response.Body.Bytes(), &streak); err != nil {
		t.Fatal(err)
	}

	return streak
}
