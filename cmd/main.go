package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"
	"url-shortener/internal/config"
	"url-shortener/internal/delivery"
	"url-shortener/internal/delivery/urlshortenerhandler"
	"url-shortener/internal/domain/click"
	"url-shortener/internal/idgen"
	"url-shortener/internal/infrastructure/clickhouseadapter"
	"url-shortener/internal/infrastructure/redisadapter"
	"url-shortener/internal/service/urlshortenersvc"

	"github.com/redis/go-redis/v9"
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

	idRedis := redis.NewClient(&redis.Options{Addr: cfg.RedisConfig.IDRedis})
	urlRedis := redis.NewClusterClient(&redis.ClusterOptions{Addrs: cfg.RedisConfig.URLRedis})

	urlRepo := redisadapter.NewURLRepository(urlRedis)
	idRepo := redisadapter.NewIDRangeManager(idRedis)

	perm, _ := idgen.NewFF1Permutation([]byte(cfg.KMSConfig.Secret), []byte(cfg.KMSConfig.Tweak))
	allocator, _ := idgen.NewRangeAllocator(idRepo, 5)
	codec := idgen.NewBase62Codec()
	idgen := idgen.NewGenerator(allocator, codec, perm)

	urlshortenersvc := urlshortenersvc.New(urlRepo, idgen)
	urlshortenerhandler.New(server, urlshortenersvc).RegisterRoutes()

	clickhouseadapter, err := clickhouseadapter.New(appCtx, cfg.ClickhouseConfig)

	if err != nil {
		stop()
		log.Printf("failed to connect to clickhouse")
	}
	defer clickhouseadapter.Close()

	if err := clickhouseadapter.EnsureSchema(appCtx); err != nil {
		log.Fatal(err)
	}

	go func() {
		if err := server.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server failed %v", err)
			stop()
		}
	}()

	<-appCtx.Done()

	log.Println("Shutting down gracefully")
	stop()

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown failed: %w", err)
	}

	log.Println("Shutdown complete")
}
