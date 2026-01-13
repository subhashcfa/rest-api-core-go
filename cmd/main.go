package main

import (
	"log"
	"net/http"

	"github.com/joho/godotenv"
	"github.com/subhashcfa/config"
	"github.com/subhashcfa/internals/routes"
)

func main() {

	// 🔹 Load env file ONCE
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	cfg := config.LoadConfig()

	log.Println("Database URL:", cfg)

	// database connection here
	config.ConnectDb(cfg.DatabaseURL)

	// routes setup here

	routes.SetupRoutes()

	// server starting pot
	log.Printf("Server running on port %s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, nil))

}
