package main

import (
	"context"
	"log"
	"os"

	"github.com/avishayzamir/mailbox-org-hierarchy/internal/api"
	"github.com/avishayzamir/mailbox-org-hierarchy/internal/repository"
	"github.com/avishayzamir/mailbox-org-hierarchy/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/mailbox_org?sslmode=disable"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("unable to connect to database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("unable to ping database: %v", err)
	}

	repo := repository.NewEmployeeRepository(pool)
	svc := service.NewMailboxService(repo)
	handler := api.NewHandler(svc)

	r := gin.Default()
	r.GET("/api/v1/mailboxes", handler.ListMailboxes)

	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}

	log.Printf("starting server on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
