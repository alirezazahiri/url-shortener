package urlshortenerdto

type RetrieveRequest struct {
	Code string `json:"code" binding:"required"`
}

type RetrieveResponse struct {
	URL string `json:"url"`
}
