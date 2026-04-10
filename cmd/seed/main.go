package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/avishayzamir/mailbox-org-hierarchy/db/seeds"
	"github.com/jackc/pgx/v5"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5433/mailbox_org?sslmode=disable"
	}

	conn, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		log.Fatalf("unable to connect to database: %v", err)
	}
	defer conn.Close(context.Background())

	raw := seeds.DefaultSeedData()
	computed, err := seeds.BuildHierarchy(raw)
	if err != nil {
		log.Fatalf("invalid seed data: %v", err)
	}

	if err := seeds.InsertAll(context.Background(), conn, computed); err != nil {
		log.Fatalf("seed failed: %v", err)
	}

	fmt.Printf("seeded %d employees successfully\n", len(computed))
}
