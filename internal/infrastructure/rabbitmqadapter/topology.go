package rabbitmqadapter

import (
	"context"
	"errors"
	"fmt"
	"url-shortener/internal/config"

	amqp "github.com/rabbitmq/amqp091-go"
)

func (a *Adapter) DeclareTopology(
	ctx context.Context,
	cfg config.RabbitMQConfig,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if cfg.Exchange == "" ||
		cfg.ExchangeType == "" ||
		cfg.Queue == "" ||
		cfg.RoutingKey == "" ||
		cfg.RetryExchange == "" ||
		cfg.RetryQueue == "" ||
		cfg.RetryRoutingKey == "" ||
		cfg.DeadLetterExchange == "" ||
		cfg.DeadLetterQueue == "" ||
		cfg.DeadLetterRoutingKey == "" {
		return errors.New("incomplete rabbitmq topology configuration")
	}

	if cfg.RetryDelayMs <= 0 {
		return errors.New("retry delay must be positive")
	}

	ch := a.consumerChannel

	// Main exchange.
	if err := ch.ExchangeDeclare(
		cfg.Exchange,
		cfg.ExchangeType,
		true, false, false, false, nil,
	); err != nil {
		return fmt.Errorf("declare main exchange: %w", err)
	}

	// Retry exchange.
	if err := ch.ExchangeDeclare(
		cfg.RetryExchange,
		"direct",
		true, false, false, false, nil,
	); err != nil {
		return fmt.Errorf("declare retry exchange: %w", err)
	}

	// Dead-letter exchange.
	if err := ch.ExchangeDeclare(
		cfg.DeadLetterExchange,
		"direct",
		true, false, false, false, nil,
	); err != nil {
		return fmt.Errorf("declare dead-letter exchange: %w", err)
	}

	// Main queue.
	mainQueue, err := ch.QueueDeclare(
		cfg.Queue,
		true, false, false, false,
		amqp.Table{
			"x-dead-letter-exchange":    cfg.DeadLetterExchange,
			"x-dead-letter-routing-key": cfg.DeadLetterRoutingKey,
		},
	)
	if err != nil {
		return fmt.Errorf("declare main queue: %w", err)
	}

	if err := ch.QueueBind(
		mainQueue.Name,
		cfg.RoutingKey,
		cfg.Exchange,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("bind main queue: %w", err)
	}

	// Retry queue.
	retryQueue, err := ch.QueueDeclare(
		cfg.RetryQueue,
		true, false, false, false,
		amqp.Table{
			"x-message-ttl":             cfg.RetryDelayMs,
			"x-dead-letter-exchange":    cfg.Exchange,
			"x-dead-letter-routing-key": cfg.RoutingKey,
		},
	)
	if err != nil {
		return fmt.Errorf("declare retry queue: %w", err)
	}

	if err := ch.QueueBind(
		retryQueue.Name,
		cfg.RetryRoutingKey,
		cfg.RetryExchange,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("bind retry queue: %w", err)
	}

	// Dead-letter queue.
	dlq, err := ch.QueueDeclare(
		cfg.DeadLetterQueue,
		true, false, false, false, nil,
	)
	if err != nil {
		return fmt.Errorf("declare dead-letter queue: %w", err)
	}

	if err := ch.QueueBind(
		dlq.Name,
		cfg.DeadLetterRoutingKey,
		cfg.DeadLetterExchange,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("bind dead-letter queue: %w", err)
	}

	return nil
}
