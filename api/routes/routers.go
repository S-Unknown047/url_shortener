package routes

import (
	"fmt"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func SetupRouters() *http.Server {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env file")
	}
	router := http.NewServeMux()

	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("This is db setup")
		w.Write([]byte("<h1>  The Game Begins </h1>"))
	})

	router.HandleFunc("GET /url/{url}", RedirectURL)

	router.HandleFunc("POST /shorten", UrlFilter)

	PORT := os.Getenv("APP_PORT")
	fmt.Println("Server running on port", PORT)

	run := http.Server{
		Addr:    PORT,
		Handler: router,
	}

	return &run
}
