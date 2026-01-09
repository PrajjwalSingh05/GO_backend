package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"go_backend/internal/db"
	"go_backend/internal/locale"
	"go_backend/internal/server"
)

func main() {
	port := flag.String("port", "", "HTTP port to listen on (default: $PORT or 8080)")
	dbURL := flag.String("db", "", "Database URL (default: $DATABASE_URL)")
	localesDir := flag.String("locales", "", "Locales directory (default: ./locales)")
	flag.Parse()

	// Load environment variables from .env if present (non-fatal if missing).
	_ = godotenv.Load()

	if _, err := db.Connect(*dbURL); err != nil {
		log.Fatalf("connect db: %v", err)
	}

	// Ensure schema is up-to-date (adds new columns like accent_color/text_color).
	if err := db.Migrate(); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	bundle, err := locale.NewBundle(*localesDir)
	if err != nil {
		log.Fatalf("load locales: %v", err)
	}

	r := server.NewRouter(bundle)

	p := *port
	if p == "" {
		if env := os.Getenv("PORT"); env != "" {
			p = env
		} else {
			p = "8080"
		}
	}

	addr := fmt.Sprintf(":%s", p)
	log.Printf("HTTP server listening on %s", addr)
	if err := r.Run(addr); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}




