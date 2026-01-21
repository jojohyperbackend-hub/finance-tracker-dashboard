package main

import (
	"log"
	"net/http"
	"os"

	"finance-tracker/database"
	"finance-tracker/handler"
	"finance-tracker/route"

	"github.com/joho/godotenv"
)

func main() {

	// Load ENV first (WAJIB)
	if err := godotenv.Load(); err != nil {
		log.Fatal("Failed to load .env file")
	}

	// Connect Database (SETELAH env loaded)
	db := database.ConnectDB()
	handler.InitDB(db)

	// HTTP Mux
	mux := http.NewServeMux()

	// Register Routes
	route.RegisterGetRoutes(mux)
	route.RegisterPostRoutes(mux)

	// Server Port
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Server running on port :" + port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
