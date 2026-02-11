package main

import (
	"fmt"
	databasepsql "github/S-Unknown047/urlShortener/api/databasePsql"
	"github/S-Unknown047/urlShortener/api/routes"
	"github/S-Unknown047/urlShortener/api/utils"
	"log"
	"os"
)

func main() {
	var command string
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	if command == "migrate" {
		db := databasepsql.Client()
		defer db.Close()
		utils.CreateTables(db)

		return
	}

	server := routes.SetupRouters()
	fmt.Println("Server running on port 8080	")
	log.Fatal(server.ListenAndServe())
}
