package urlshortenerdto

type RetrieveRequest struct {
	Code string `json:"code"`
}

type RetrieveResponse struct {
	URL string `json:"url"`
}
