package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/jackc/pgx/v5"
)

func main() {
	direction := flag.String("direction", "up", "migration direction: up or down")
	flag.Parse()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/mailbox_org?sslmode=disable"
	}

	conn, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		log.Fatalf("unable to connect to database: %v", err)
	}
	defer conn.Close(context.Background())

	var filename string
	switch *direction {
	case "up":
		filename = "001_create_employees.up.sql"
	case "down":
		filename = "001_create_employees.down.sql"
	default:
		log.Fatalf("invalid direction: %s (must be up or down)", *direction)
	}

	path := filepath.Join("db", "migrations", filename)
	sql, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("unable to read migration file %s: %v", path, err)
	}

	if _, err := conn.Exec(context.Background(), string(sql)); err != nil {
		log.Fatalf("migration %s failed: %v", filename, err)
	}

	fmt.Printf("migration %s applied successfully\n", filename)
}
