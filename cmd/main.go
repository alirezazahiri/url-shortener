package main

import (
	"url-shortener/internal/config"
	"url-shortener/internal/delivery"
)

func main() {
	cfg := config.Load("config.yml")
	server := delivery.NewServer(cfg)

	server.Start()
}
