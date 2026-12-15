package main

import (
	"url-shortener/internal/config"
	"url-shortener/internal/delivery"
	"url-shortener/internal/delivery/urlshortenerhandler"
)

func main() {
	cfg := config.Load("config.yml")
	server := delivery.NewServer(cfg)

	urlshortenerhandler := urlshortenerhandler.New(server)
	urlshortenerhandler.RegisterRoutes()

	server.Start()
}
