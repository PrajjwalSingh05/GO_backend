package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/joho/godotenv"

	"go_backend/internal/db"
)

func main() {
	dbURL := flag.String("db", "", "Database URL (default: $DATABASE_URL)")
	flag.Parse()

	// Load environment variables from .env if present (non-fatal if missing).
	_ = godotenv.Load()

	if _, err := db.Connect(*dbURL); err != nil {
		log.Fatalf("connect db: %v", err)
	}
	if err := db.Migrate(); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	fmt.Println("Migration completed successfully.")
}




