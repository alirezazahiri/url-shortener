package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"url-shortener/internal/config"
	"url-shortener/internal/infrastructure/clickhouseadapter"
	"url-shortener/internal/infrastructure/rabbitmqadapter"
	"url-shortener/internal/service/clicktrackingsvc"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	if err := run(); err != nil {
		log.Printf("clicktracking service failed: %v", err)
		os.Exit(1)
	}
}

func run() error {
	appCtx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	cfg := config.Load("config.yml")

	ch, err := clickhouseadapter.New(appCtx, cfg.ClickhouseConfig)
	if err != nil {
		return fmt.Errorf("connect to clickhouse: %w", err)
	}

	defer func() {
		start := time.Now()
		ch.Close()
		log.Printf("clickhouse closed (took %s)", time.Since(start))
	}()

	if err := ch.EnsureSchema(appCtx); err != nil {
		return fmt.Errorf("ensure clickhouse schema: %w", err)
	}

	rabbit, err := rabbitmqadapter.New(cfg.RabbitMQConfig)
	if err != nil {
		return fmt.Errorf("connect to rabbitmq: %w", err)
	}

	defer func() {
		start := time.Now()
		if err := rabbit.Close(); err != nil {
			log.Printf("rabbitmq close failed: %v", err)
		}
		log.Printf("rabbitmq closed (took %s)", time.Since(start))
	}()

	if err := rabbit.DeclareTopology(appCtx, cfg.RabbitMQConfig); err != nil {
		return fmt.Errorf("declare rabbitmq topology: %w", err)
	}

	handler := clicktrackingsvc.NewEventHandler(ch)

	log.Println("click consumer started")

	start := time.Now()
	err = rabbit.Consume(appCtx, handler)
	log.Printf("click consumer stopped (took %s)", time.Since(start))

	if err != nil {
		if appCtx.Err() == nil {
			return fmt.Errorf("consume click events: %w", err)
		}
	}

	return nil
}
