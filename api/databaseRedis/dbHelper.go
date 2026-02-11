package databaseredis

import (
	"encoding/json"
	"fmt"
	"github/S-Unknown047/urlShortener/api/model"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// InsertRedis inserts data into Redis with an expiration time

func InsertRedis(data model.Url) error {

	client := Client(0)

	defer client.Close()

	redisData, err := json.Marshal(data)
	fmt.Println("Data redis ", redisData)
	if err != nil {
		fmt.Println("Error marshalling data:", err)
		return err
	}

	err = client.Set(ctx, "key"+data.ShortUrlID, redisData, time.Hour*6).Err()
	if err != nil {
		fmt.Println("Error inserting data into Redis:", err)
		return err
	}

	fmt.Println("Data inserted into Redis successfully")
	return nil
}

// SearchInRedis retrieves data from Redis by key.
func SearchInRedis(key string, dbno int) (model.Url, error) {
	client := Client(dbno)
	defer client.Close()

	val, err := client.Get(ctx, "key"+key).Result()

	if err != nil {
		fmt.Println("Error fetching data from Redis:", err)
		return model.Url{}, err
	}

	var UrlVal model.Url
	err = json.Unmarshal([]byte(val), &UrlVal)
	if err != nil {
		fmt.Println("Error unmarshalling data:", err)
		return model.Url{}, err
	}

	fmt.Println("Data retrieved from Redis successfully")
	return UrlVal, nil
}

func MiddleAddIp(ip string, countLeft int, time_expiry int) {
	client := Client(1)
	defer client.Close()

	error := client.Set(ctx, "key"+ip, countLeft, time.Duration(time_expiry)*time.Second).Err()

	if error != nil {
		fmt.Println("Error while Setting data ", error)
	}
}

func AddIp(ip string, countLeft int) {

	godotenv.Load()
	time_expiry, _ := strconv.Atoi(os.Getenv("RATE_LIMIT_TIME"))

	MiddleAddIp(ip, countLeft, time_expiry)

}

func UpdateIP(ip string, countLeft int, timeLeft time.Duration) {
	MiddleAddIp(ip, countLeft, int(timeLeft))
}

func SearchIp(ip string) (int, error, time.Duration) {
	client := Client(1)
	defer client.Close()

	val, err := client.Get(ctx, "key"+ip).Result()

	if err != nil {
		fmt.Println("Error while fetching Data", err)
		return -1, err, -1
	}

	intCount, _ := strconv.Atoi(val)

	timeDurationLeft, errors := client.TTL(ctx, "key"+ip).Result()

	if errors != nil {
		fmt.Println("Error while Fetching time Duration", err)
		return intCount, err, -1
	}

	return intCount, err, timeDurationLeft
}
