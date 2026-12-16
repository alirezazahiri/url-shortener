package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"
	"url-shortener/internal/config"
	"url-shortener/internal/delivery"
	"url-shortener/internal/delivery/urlshortenerhandler"
	"url-shortener/internal/idgen"
	"url-shortener/internal/repository/urlshortenerrepo"
	"url-shortener/internal/service/urlshortenersvc"
)

func main() {
	appCtx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	cfg := config.Load("config.yml")
	server := delivery.NewServer(cfg, "v1")

	perm, _ := idgen.NewFF1Permutation([]byte(cfg.KMSConfig.Secret), []byte(cfg.KMSConfig.Tweak))
	allocator := idgen.NewMemoryAllocator(0, 99999)
	codec := idgen.NewBase62Codec()
	idgen := idgen.NewGenerator(allocator, codec, perm)

	urlshortenerrepo := urlshortenerrepo.New()
	urlshortenersvc := urlshortenersvc.New(urlshortenerrepo, idgen)
	urlshortenerhandler.New(server, urlshortenersvc).RegisterRoutes()

	go func() { server.Start(stop) }()

	<-appCtx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown failed: %w", err)
	}
}
