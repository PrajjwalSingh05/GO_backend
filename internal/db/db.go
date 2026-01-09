package db

import (
	"fmt"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DB is the global database handle.
var DB *gorm.DB

// Connect initializes a PostgreSQL connection using DATABASE_URL.
// If databaseURL is empty, it falls back to the DATABASE_URL environment variable.
func Connect(databaseURL string) (*gorm.DB, error) {
	if databaseURL == "" {
		databaseURL = os.Getenv("DATABASE_URL")
	}
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is not set")
	}

	d, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	DB = d
	return DB, nil
}
