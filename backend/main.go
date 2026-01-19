package main

import (
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"linguaspark/internal/database"
	"linguaspark/internal/handlers"
)

func main() {
	// Initialize database
	db, err := database.InitDB()
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	// Create tables
	if err := database.CreateTables(db); err != nil {
		log.Fatal("Failed to create tables:", err)
	}

	// Setup router
	r := gin.Default()

	// CORS configuration
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:5173", "http://localhost:3000"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	config.AllowCredentials = true
	r.Use(cors.New(config))

	// API routes
	api := r.Group("/api")
	{
		api.GET("/decks", handlers.GetDecks(db))
		api.POST("/decks", handlers.CreateDeck(db))
		api.GET("/decks/:id", handlers.GetDeck(db))
		api.PUT("/decks/:id", handlers.UpdateDeck(db))
		api.DELETE("/decks/:id", handlers.DeleteDeck(db))

		api.GET("/decks/:id/words", handlers.GetWords(db))
		api.POST("/decks/:id/words", handlers.CreateWord(db))
		api.PUT("/words/:id", handlers.UpdateWord(db))
		api.DELETE("/words/:id", handlers.DeleteWord(db))

		api.GET("/decks/:id/quiz", handlers.GetQuiz(db))
		api.GET("/decks/:id/flashcards", handlers.GetFlashcards(db))

		api.POST("/associations", handlers.CreateAssociation(db))
		api.GET("/decks/:id/associations", handlers.GetAssociations(db))
		api.DELETE("/associations/:id", handlers.DeleteAssociation(db))

		api.GET("/streak", handlers.GetStreak(db))
		api.POST("/streak", handlers.UpdateStreak(db))
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

