package routes

import (
	"fmt"
	databasepsql "github/S-Unknown047/urlShortener/api/databasePsql"
	databaseredis "github/S-Unknown047/urlShortener/api/databaseRedis"
	"github/S-Unknown047/urlShortener/api/model"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func ResolveUrl(Rawurl string, ip string) model.Response {
	godotenv.Load()
	responseInternal, err := databaseredis.SearchInRedis(Rawurl, 0)
	fmt.Println("response Redis ", responseInternal)

	if err == redis.Nil {
		fmt.Println("Not found in redis, fetching from psql")
		responseInternal = databasepsql.Search(Rawurl)
		databaseredis.InsertRedis(responseInternal)

	} else if err != nil {
		fmt.Println("Error Found ", err)
	}

	fmt.Println("Response \n", responseInternal)

	count, err, durationLeft := databaseredis.SearchIp(ip)

	countLeft, _ := strconv.Atoi(os.Getenv("RATE_LIMIT"))
	// time_expiry, _ := strconv.Atoi(os.Getenv("RATE_LIMIT_TIME"))

	fmt.Printf("Counting %d, durationLeft %d", count, durationLeft)
	if err == redis.Nil || count == -1 {
		fmt.Println("Not found ")

		databaseredis.AddIp(ip, countLeft)
	} else {

		if durationLeft < 0 {
			databaseredis.AddIp(ip, countLeft)
		} else {
			if count <= 0 {

				fmt.Println("data Fetching limit over rest in duration ", durationLeft.Seconds())
				return model.Response{}
			} else {
				count -= 1
				databaseredis.UpdateIP(ip, count, durationLeft)
			}
		}
	}

	response := model.Response{
		URL:                 responseInternal.Url,
		CustomShort:         responseInternal.Shorturl,
		XRateLimitRemaining: responseInternal.XrateLimitRemaining,
	}

	return response
}

func GetIp(w http.ResponseWriter, r *http.Request) string {
	xForwardedFor := r.Header.Get("X-Forwarded-For")
	if xForwardedFor != "" {
		// The header can be a comma-separated list: "client, proxy1, proxy2"
		// The first IP is usually the original client
		ips := strings.Split(xForwardedFor, ",")
		return strings.TrimSpace(ips[0])
	}

	// 2. Fallback to X-Real-IP (used by some proxies)
	xRealIP := r.Header.Get("X-Real-IP")
	if xRealIP != "" {
		return xRealIP
	}

	// 3. Final fallback to RemoteAddr
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	return ip
}
