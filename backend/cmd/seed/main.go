package main

import (
	"context"
	"fmt"
	"os"

	"github.com/efzynx/MyPOS/backend/internal/postgres"
	"github.com/efzynx/MyPOS/backend/internal/seed"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	password := os.Getenv("MYPOS_SEED_PASSWORD")
	if databaseURL == "" || password == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL and MYPOS_SEED_PASSWORD are required")
		os.Exit(1)
	}
	ctx := context.Background()
	repo, err := postgres.New(ctx, databaseURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer repo.Close()
	if err := seed.Dummy(ctx, repo.Queries(), password); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Dummy template data seeded")
}
