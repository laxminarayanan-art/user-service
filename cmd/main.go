// Entry point of the app 
package main

import (
	"log"
	"net/http"
	"user-service/config"
	"user-service/internal/routes"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	// Initialize DB
	db, err := config.ConnectDB(cfg)
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}

	// Setup router
	r := routes.SetupRoutes(db)

	// Start server
	addr := ":" + cfg.Port
	log.Printf("Server running on %s", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}

