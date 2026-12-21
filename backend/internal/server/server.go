package server

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"linguaspark/internal/handlers"
)

const maxBodyBytes = 32 << 10

func New(db *sql.DB) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	if gin.Mode() != gin.TestMode {
		router.Use(gin.Logger())
	}
	router.Use(limitBody())

	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:5173", "http://127.0.0.1:5173", "http://localhost:3000"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	config.AllowCredentials = true
	router.Use(cors.New(config))

	api := router.Group("/api")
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

	return router
}

func HTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

func limitBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
		}
		c.Next()
	}
}
