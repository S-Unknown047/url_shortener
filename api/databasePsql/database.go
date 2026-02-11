package databasepsql

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func Client() *pgxpool.Pool {

	ctx := context.Background()

	err := godotenv.Load(".env")
	if err != nil {
		fmt.Println("Error loading .env file:", err)
		os.Exit(1)
	}

	url := os.Getenv("DATABASE_URL")

	fmt.Println("URL ", url)
	conn, err := pgxpool.New(ctx, url)

	if err != nil {
		fmt.Println("Unable to connect to database:", err)
		os.Exit(1)
	}

	return conn
}
