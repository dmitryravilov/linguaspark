package main

import (
	"log"
	"net"
	"os"

	"linguaspark/internal/database"
	"linguaspark/internal/server"
)

func main() {
	db, err := database.InitDB()
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	if err := database.CreateTables(db); err != nil {
		log.Fatal("Failed to create tables:", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	host := os.Getenv("HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	addr := net.JoinHostPort(host, port)

	if host != "127.0.0.1" && host != "localhost" && host != "::1" && os.Getenv("LINGUASPARK_ALLOW_REMOTE") != "1" {
		log.Fatal("Refusing to listen off localhost. Set LINGUASPARK_ALLOW_REMOTE=1 only if you intend to expose this unauthenticated API.")
	}

	log.Printf("LinguaSpark listening on http://%s", addr)
	if err := server.HTTPServer(addr, server.New(db)).ListenAndServe(); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
