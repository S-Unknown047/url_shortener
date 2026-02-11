package helper

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"
)

func ValidateURL(rawurl string) bool {
	// Add URL validation logic here
	if rawurl[0:4] != "http" && rawurl[0:5] != "https" {
		rawurl = "http://" + rawurl
	}
	u, err := url.ParseRequestURI(rawurl)
	if err != nil {
		fmt.Println("Invalid Url parse error:", err)
		return false
	}

	if u.Host == "" || u.Host == "localhost" || u.RawQuery != "" {
		fmt.Println("Invalid Url")
		return false
	}

	return true
}

func ValidateReach(rawUrl string) bool {
	// Add URL reachability logic here

	client := http.Client{
		Timeout: 5 * time.Second, // 5 seconds
	}

	res, err := client.Head(rawUrl)
	if err != nil {
		fmt.Println("Error reaching URL:", err)
		return false
	}
	defer res.Body.Close()

	fmt.Println("Response status code:", res.StatusCode)

	if res.StatusCode >= 200 && res.StatusCode < 400 {
		return true
	}

	return false
}

func CheckForHttp(rawurl string) string {
	if rawurl[0:4] != "http" && rawurl[0:5] != "https" {
		rawurl = "https://" + rawurl
		return rawurl
	}
	return rawurl

}

func CheckForOurDomain(raw string) bool {

	u, _ := url.ParseRequestURI(raw)
	fmt.Println(os.Getenv("DOMAIN"))

	if u.Host == os.Getenv("DOMAIN") {
		fmt.Println("URL belongs to our domain")
		return true
	}

	if u.Host == "www."+os.Getenv("DOMAIN") || u.Host == "http://www."+os.Getenv("DOMAIN") || u.Host == "https://www."+os.Getenv("DOMAIN") || u.Host == "http://"+os.Getenv("DOMAIN") || u.Host == "https://"+os.Getenv("DOMAIN") {
		fmt.Println("URL belongs to our domain")
		return true
	}
	return false

}

// this function is to check wether the given url is a valid short url

func CheckShortUrl(rawurl string) bool {

	url, err := url.Parse(rawurl)

	if err != nil {
		fmt.Println("This is a invalid Short URL ", err)
	}

	if 2 <= len(url.Path) && len(url.Path) <= 6 {
		Url := url.Path
		for i := 0; i <= len(url.Path); i++ {
			if (65 <= Url[i] && Url[i] <= 90) || (97 <= Url[i] && Url[i] <= 122) || (0 <= Url[i] && Url[i] <= 57) {
				fmt.Println("Valid Url")
				return true
			}
		}
	}

	return false

}

func RateLimit() {

}
