package model

import "time"

type Request struct {
	URL    string        `json:"url"`
	Expiry time.Duration `json:"expiry"`
}

type Response struct {
	URL                 string        `json:"url"`
	CustomShort         string        `json:"shorturl"`
	Expiry              time.Duration `json:"expiry"`
	XRateLimitRemaining int           `json:"rate_limit"`
}

type Url struct {
	ID                  int
	ShortUrlID          string
	Url                 string
	Shorturl            string
	CreatedAt           time.Time
	RateLimitTime       time.Duration
	XrateLimitRemaining int
}
