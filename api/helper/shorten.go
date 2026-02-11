package helper

import (
	"fmt"
	databasepsql "github/S-Unknown047/urlShortener/api/databasePsql"
	"github/S-Unknown047/urlShortener/api/model"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

func ShortenURL(Rawurl model.Request) {

	// we are taking the long url and converting it into short url
	// base  62 enconding  a-z A-Z 0-9
	godotenv.Load()

	ind := databasepsql.GetIndex()
	temp := ind

	temp = temp + 1
	const base = 62
	charset := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	var shorturl string = ""

	for temp > 0 {
		remainder := temp % base
		shorturl = string(charset[remainder]) + shorturl
		temp = temp / base
	}

	fmt.Println("Short url is :", shorturl)

	databasepsql.UpdateIndex(ind + 1)

	fmt.Println("Index is :", ind)

	valRate, _ := strconv.Atoi(os.Getenv("RATE_LIMIT"))
	valTime, _ := strconv.Atoi(os.Getenv("RATE_LIMIT_TIME"))

	data := model.Url{
		ID:                  ind,
		ShortUrlID:          shorturl,
		Url:                 Rawurl.URL,
		Shorturl:            "https://" + shorturl,
		CreatedAt:           time.Now(),
		RateLimitTime:       time.Duration(valTime) * time.Second,
		XrateLimitRemaining: valRate,
	}

	fmt.Println("Data ", data)

	databasepsql.InsertData(data)

}
