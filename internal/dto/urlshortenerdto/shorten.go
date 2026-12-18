package urlshortenerdto

import "time"

type ShortenRequest struct {
	URL    string        `json:"url", binding:"required"`
	Expiry time.Duration `json:"expiry"`
}

type ShortenResponse struct {
	Code string `json:"code"`
}
