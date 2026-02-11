package routes

import (
	"encoding/json"
	"fmt"
	"github/S-Unknown047/urlShortener/api/helper"
	"github/S-Unknown047/urlShortener/api/model"
	"net/http"
)

func UrlFilter(w http.ResponseWriter, r *http.Request) {
	var req model.Request
	w.Header().Set("Content-Type", "application/json")
	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Println("Erro decoding json", err)
		json.NewEncoder(w).Encode("Invalid json request")
		return
	}

	fmt.Println("This is request Object:", req)

	// validate url given by user
	if !helper.ValidateURL(req.URL) {
		w.Header().Set("Error", "Invalid URL")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode("Invalid URL")
		return
	}

	fmt.Println("URL is valid")

	req.URL = helper.CheckForHttp(req.URL)

	fmt.Println("URL after checking for http:", req.URL)

	if !helper.ValidateReach(req.URL) {
		fmt.Println("URL not reachable")
	}

	if helper.CheckForOurDomain(req.URL) {
		w.Header().Set("Error", "URL belongs to our domain")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode("URL belongs to our domain")
		return
	}

	helper.ShortenURL(req)
}

func RedirectURL(w http.ResponseWriter, r *http.Request) {

	shortUrl := r.PathValue("url")
	fmt.Println("Short URL ", shortUrl)
	if !helper.CheckShortUrl(shortUrl) {
		fmt.Println("Wrong ShortUrl")
		return
	}
	ip := GetIp(w, r)
	response := ResolveUrl(shortUrl, ip)

	json.NewEncoder(w).Encode(response)

}
