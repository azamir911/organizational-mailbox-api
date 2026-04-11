package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/avishayzamir/mailbox-org-hierarchy/db/seeds"
	"github.com/jackc/pgx/v5"
)

func main() {
	large := flag.Bool("large", false, "generate 500,000 employees (default: 34)")
	flag.Parse()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/mailbox_org?sslmode=disable"
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		log.Fatalf("unable to connect to database: %v", err)
	}
	defer conn.Close(ctx)

	start := time.Now()

	var computed []seeds.ComputedEmployee

	if *large {
		log.Println("generating 500,000 employees...")
		raw := seeds.GenerateLargeSeedData(500_000)
		log.Printf("generated %d seed records in %s", len(raw), time.Since(start))

		t := time.Now()
		computed, err = seeds.BuildHierarchy(raw)
		if err != nil {
			log.Fatalf("invalid seed data: %v", err)
		}
		log.Printf("computed hierarchy in %s", time.Since(t))

		t = time.Now()
		if err := seeds.BulkInsertAll(ctx, conn, computed); err != nil {
			log.Fatalf("seed failed: %v", err)
		}
		log.Printf("inserted %d rows via COPY in %s", len(computed), time.Since(t))
	} else {
		raw := seeds.DefaultSeedData()
		computed, err = seeds.BuildHierarchy(raw)
		if err != nil {
			log.Fatalf("invalid seed data: %v", err)
		}
		if err := seeds.InsertAll(ctx, conn, computed); err != nil {
			log.Fatalf("seed failed: %v", err)
		}
	}

	fmt.Printf("seeded %d employees in %s\n", len(computed), time.Since(start))
}
