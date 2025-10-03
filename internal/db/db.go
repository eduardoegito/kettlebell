package db

import (
	"fmt"
	"log"
	"os"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

var DB *sqlx.DB

func Init() {
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		log.Fatal("DATABASE_URL env var not set")
	}

	var err error
	DB, err = sqlx.Connect("postgres", connStr)
	if err != nil {
		log.Fatalf("cannot connect to database: %v", err)
	}
	log.Println("DB connected")

	// Run migrations (simple for demo)
	if _, err := DB.Exec(migrationSQL); err != nil {
		log.Fatalf("migration failed: %v", err)
	}
}

const migrationSQL = `
CREATE TABLE IF NOT EXISTS workouts (
	id SERIAL PRIMARY KEY,
	date DATE NOT NULL,
	reps INT NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
`
