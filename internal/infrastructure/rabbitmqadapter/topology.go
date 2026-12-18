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
		cfg.Queue == "" ||
		cfg.RoutingKey == "" ||
		cfg.DeadLetterExchange == "" ||
		cfg.DeadLetterQueue == "" ||
		cfg.DeadLetterRoutingKey == "" {
		return errors.New("rabbitmq topology configuration is incomplete")
	}

	ch := a.consumerChannel

	if err := ch.ExchangeDeclare(
		cfg.Exchange,
		cfg.ExchangeType,
		true,  // durable
		false, // auto-delete
		false, // internal
		false, // no-wait
		nil,
	); err != nil {
		return fmt.Errorf("declare click exchange: %w", err)
	}

	if err := ch.ExchangeDeclare(
		cfg.DeadLetterExchange,
		"direct",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("declare dead-letter exchange: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	args := amqp.Table{
		"x-dead-letter-exchange":    cfg.DeadLetterExchange,
		"x-dead-letter-routing-key": cfg.DeadLetterRoutingKey,
	}

	queue, err := ch.QueueDeclare(
		cfg.Queue,
		true,  // durable
		false, // auto-delete
		false, // exclusive
		false, // no-wait
		args,
	)
	if err != nil {
		return fmt.Errorf("declare click queue: %w", err)
	}

	if err := ch.QueueBind(
		queue.Name,
		cfg.RoutingKey,
		cfg.Exchange,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("bind click queue: %w", err)
	}

	dlq, err := ch.QueueDeclare(
		cfg.DeadLetterQueue,
		true,
		false,
		false,
		false,
		nil,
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
