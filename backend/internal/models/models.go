package models

import "time"

type Deck struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Language    string    `json:"language"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	WordCount   int       `json:"word_count,omitempty"`
}

type Word struct {
	ID           int           `json:"id"`
	DeckID       int           `json:"deck_id"`
	Word         string        `json:"word"`
	Translation  string        `json:"translation"`
	Example      string        `json:"example"`
	CreatedAt    time.Time     `json:"created_at"`
	Associations []Association `json:"associations,omitempty"`
}

type Association struct {
	ID        int       `json:"id"`
	WordID    int       `json:"word_id"`
	Type      string    `json:"type"` // "emoji", "image", "related"
	Value     string    `json:"value"`
	CreatedAt time.Time `json:"created_at"`
}

type Streak struct {
	ID                int    `json:"id"`
	UserID            string `json:"user_id"`
	CurrentStreak     int    `json:"current_streak"`
	LongestStreak     int    `json:"longest_streak"`
	LastPracticeDate  string `json:"last_practice_date"`
	TotalPracticeDays int    `json:"total_practice_days"`
}

type QuizQuestion struct {
	WordID        int      `json:"word_id"`
	Word          string   `json:"word"`
	Translation   string   `json:"translation"`
	Options       []string `json:"options"`
	CorrectAnswer string   `json:"correct_answer"`
}
