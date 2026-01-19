package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"linguaspark/internal/models"
)

func GetStreak(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := "default" // In a real app, get from auth

		var streak models.Streak
		err := db.QueryRow(
			"SELECT id, user_id, current_streak, longest_streak, last_practice_date, total_practice_days FROM streaks WHERE user_id = ?",
			userID,
		).Scan(&streak.ID, &streak.UserID, &streak.CurrentStreak, &streak.LongestStreak, &streak.LastPracticeDate, &streak.TotalPracticeDays)

		if err == sql.ErrNoRows {
			// Create default streak
			streak = models.Streak{
				UserID:           userID,
				CurrentStreak:    0,
				LongestStreak:    0,
				LastPracticeDate: "",
				TotalPracticeDays: 0,
			}
		} else if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, streak)
	}
}

func UpdateStreak(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := "default"
		today := time.Now().Format("2006-01-02")

		var streak models.Streak
		err := db.QueryRow(
			"SELECT id, current_streak, longest_streak, last_practice_date, total_practice_days FROM streaks WHERE user_id = ?",
			userID,
		).Scan(&streak.ID, &streak.CurrentStreak, &streak.LongestStreak, &streak.LastPracticeDate, &streak.TotalPracticeDays)

		if err == sql.ErrNoRows {
			// Create new streak
			result, err := db.Exec(
				"INSERT INTO streaks (user_id, current_streak, longest_streak, last_practice_date, total_practice_days) VALUES (?, 1, 1, ?, 1)",
				userID, today,
			)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			id, _ := result.LastInsertId()
			streak.ID = int(id)
			streak.CurrentStreak = 1
			streak.LongestStreak = 1
			streak.LastPracticeDate = today
			streak.TotalPracticeDays = 1
		} else if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		} else {
			// Update existing streak
			if streak.LastPracticeDate == today {
				// Already practiced today
				c.JSON(http.StatusOK, streak)
				return
			}

			lastDate, _ := time.Parse("2006-01-02", streak.LastPracticeDate)
			yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")

			newStreak := streak.CurrentStreak
			if streak.LastPracticeDate == yesterday {
				// Consecutive day
				newStreak++
			} else {
				// Streak broken, reset to 1
				newStreak = 1
			}

			if newStreak > streak.LongestStreak {
				streak.LongestStreak = newStreak
			}

			_, err = db.Exec(
				"UPDATE streaks SET current_streak = ?, longest_streak = ?, last_practice_date = ?, total_practice_days = total_practice_days + 1 WHERE user_id = ?",
				newStreak, streak.LongestStreak, today, userID,
			)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			streak.CurrentStreak = newStreak
			streak.LastPracticeDate = today
			streak.TotalPracticeDays++
		}

		c.JSON(http.StatusOK, streak)
	}
}

