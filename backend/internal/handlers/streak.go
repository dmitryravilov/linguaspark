package handlers

import (
	"database/sql"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"linguaspark/internal/models"
)

func GetStreak(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := "default" // In a real app, get from auth

		var streak models.Streak
		var lastPractice sql.NullString
		err := db.QueryRow(
			"SELECT id, user_id, current_streak, longest_streak, last_practice_date, total_practice_days FROM streaks WHERE user_id = ?",
			userID,
		).Scan(&streak.ID, &streak.UserID, &streak.CurrentStreak, &streak.LongestStreak, &lastPractice, &streak.TotalPracticeDays)
		streak.LastPracticeDate = calendarDay(lastPractice.String)

		if err == sql.ErrNoRows {
			streak = models.Streak{
				UserID:            userID,
				CurrentStreak:     0,
				LongestStreak:     0,
				LastPracticeDate:  "",
				TotalPracticeDays: 0,
			}
		} else if err != nil {
			serverError(c, err)
			return
		}
		c.JSON(http.StatusOK, streak)
	}
}

func UpdateStreak(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := "default"
		today := time.Now().Format("2006-01-02")
		yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")

		tx, err := db.Begin()
		if err != nil {
			serverError(c, err)
			return
		}
		defer tx.Rollback()

		var streak models.Streak
		var lastPractice sql.NullString
		err = tx.QueryRow(
			"SELECT id, user_id, current_streak, longest_streak, last_practice_date, total_practice_days FROM streaks WHERE user_id = ?",
			userID,
		).Scan(&streak.ID, &streak.UserID, &streak.CurrentStreak, &streak.LongestStreak, &lastPractice, &streak.TotalPracticeDays)
		streak.LastPracticeDate = calendarDay(lastPractice.String)

		if err == sql.ErrNoRows {
			result, insertErr := tx.Exec(
				"INSERT INTO streaks (user_id, current_streak, longest_streak, last_practice_date, total_practice_days) VALUES (?, 1, 1, ?, 1)",
				userID, today,
			)
			if insertErr != nil {
				serverError(c, insertErr)
				return
			}
			id, _ := result.LastInsertId()
			streak = models.Streak{
				ID:                int(id),
				UserID:            userID,
				CurrentStreak:     1,
				LongestStreak:     1,
				LastPracticeDate:  today,
				TotalPracticeDays: 1,
			}
		} else if err != nil {
			serverError(c, err)
			return
		} else {
			streak.UserID = userID
			if streak.LastPracticeDate != today {
				newStreak := 1
				if streak.LastPracticeDate == yesterday {
					newStreak = streak.CurrentStreak + 1
				}
				if newStreak > streak.LongestStreak {
					streak.LongestStreak = newStreak
				}
				if _, err = tx.Exec(
					"UPDATE streaks SET current_streak = ?, longest_streak = ?, last_practice_date = ?, total_practice_days = total_practice_days + 1 WHERE id = ?",
					newStreak, streak.LongestStreak, today, streak.ID,
				); err != nil {
					serverError(c, err)
					return
				}
				streak.CurrentStreak = newStreak
				streak.LastPracticeDate = today
				streak.TotalPracticeDays++
			}
		}

		if err := tx.Commit(); err != nil {
			serverError(c, err)
			return
		}

		c.JSON(http.StatusOK, streak)
	}
}

func calendarDay(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 10 {
		return value[:10]
	}

	return value
}
