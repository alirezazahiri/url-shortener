package main

import (
	"url-shortener/internal/config"
	"url-shortener/internal/delivery"
	"url-shortener/internal/delivery/urlshortenerhandler"
)

func main() {
	cfg := config.Load("config.yml")
	server := delivery.NewServer(cfg)

	urlshortenerhandler.New(server).RegisterRoutes()

	server.Start()
}
