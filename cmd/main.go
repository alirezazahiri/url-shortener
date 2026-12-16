package main

import (
	"url-shortener/internal/config"
	"url-shortener/internal/delivery"
	"url-shortener/internal/delivery/urlshortenerhandler"
	"url-shortener/internal/repository/urlshortenerrepo"
	"url-shortener/internal/service/urlshortenersvc"
)

func main() {
	cfg := config.Load("config.yml")
	server := delivery.NewServer(cfg, "v1")

	urlshortenerrepo := urlshortenerrepo.New()
	urlshortenersvc := urlshortenersvc.New(urlshortenerrepo, &cfg.KMSConfig)
	urlshortenerhandler.New(server, urlshortenersvc).RegisterRoutes()

	server.Start()
}
