package config

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func DbConn() (*pgxpool.Pool, error) {
	url := os.Getenv("DB_URL")

	pool, err := pgxpool.New(context.Background(), url)

	if err != nil {
		log.Fatal("invalid DB_URL", url)
	}

	return pool, nil
}
