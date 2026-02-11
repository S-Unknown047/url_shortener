package utils

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateTables(db *pgxpool.Pool) {
	ctx := context.Background()

	urlTable := `
	CREATE TABLE IF NOT EXISTS url (
		id  INT PRIMARY KEY,
		shorturl_ID TEXT NOT NULL,
		url TEXT NOT NULL,
		shorturl TEXT UNIQUE NOT NULL,
		created_at TIMESTAMP DEFAULT NOW(),
		rate_limit_time INTERVAL NOT NULL,
		x_rate_limit_remaining INT
	);`

	indexTable := `
	CREATE TABLE IF NOT EXISTS url_index (
		id INT PRIMARY KEY DEFAULT 	1000
	);`

	if _, err := db.Exec(ctx, urlTable); err != nil {
		log.Fatal("url table creation failed:", err)
	}
	if _, err := db.Exec(ctx, indexTable); err != nil {
		log.Fatal("index table creation failed:", err)
	}

	query := "INSERT INTO url_index( id ) VALUES( $1 )"

	_, err := db.Exec(ctx, query, 1000)

	if err != nil {
		fmt.Println("Erro while inserting value")
	}
	fmt.Println("Creation done")

}
