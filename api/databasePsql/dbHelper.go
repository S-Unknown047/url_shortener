package databasepsql

import (
	"context"
	"fmt"
	"github/S-Unknown047/urlShortener/api/model"
)

var ctx = context.Background()

func GetIndex() int {
	db := Client()
	defer db.Close()
	query := `SELECT * FROM url_index;`
	var id int

	err := db.QueryRow(ctx, query).Scan(&id)
	fmt.Println("ID ", id)

	if err != nil {
		fmt.Println("Error fetching url_index:", err)
		return -1
	}

	return id
}

func UpdateIndex(newIndex int) {

	db := Client()
	defer db.Close()
	query := `UPDATE url_index SET id = $1;`

	_, err := db.Exec(ctx, query, newIndex)
	if err != nil {
		fmt.Println("Error updating index:", err)
		return
	}

	fmt.Println("Updataion Success ")
}

func InsertData(data model.Url) {

	db := Client()
	defer db.Close()

	query := `INSERT INTO url (id, url, shorturl_ID, shorturl, created_at, rate_limit_time, x_rate_limit_remaining) VALUES ($1, $2, $3, $4, $5, $6, $7);`

	_, err := db.Exec(ctx, query, data.ID, data.Url, data.ShortUrlID, data.Shorturl, data.CreatedAt, data.RateLimitTime, data.XrateLimitRemaining)
	if err != nil {
		fmt.Println("Error inserting data:", err)
		return
	}

	fmt.Println("Data inserted successfully")

}

func Search(search string) model.Url {

	db := Client()
	defer db.Close()

	query := `SELECT * FROM url WHERE shorturl_id = $1`
	var response model.Url

	err := db.QueryRow(ctx, query, search).Scan(&response.ID, &response.ShortUrlID, &response.Url, &response.Shorturl,
		&response.CreatedAt, &response.RateLimitTime, &response.XrateLimitRemaining)

	if err != nil {
		fmt.Println("Error while fetching ROW ", err)
	}

	return response
}
