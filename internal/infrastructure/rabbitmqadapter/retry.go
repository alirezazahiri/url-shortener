package rabbitmqadapter

import (
	"context"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

const retryHeader = "x-retry-count"

func retryCount(headers amqp.Table) int {
	if headers == nil {
		return 0
	}

	switch value := headers[retryHeader].(type) {
	case int:
		return value
	case int32:
		return int(value)
	case int64:
		return int(value)
	case int16:
		return int(value)
	case byte:
		return int(value)
	default:
		return 0
	}
}

func cloneHeaders(headers amqp.Table) amqp.Table {
	result := make(amqp.Table, len(headers)+1)

	for key, value := range headers {
		result[key] = value
	}

	return result
}

func (a *Adapter) republish(
	ctx context.Context,
	delivery amqp.Delivery,
	exchange string,
	routingKey string,
	retries int,
) error {
	headers := cloneHeaders(delivery.Headers)
	headers[retryHeader] = int32(retries)

	return a.publishConfirmed(
		ctx,
		exchange,
		routingKey,
		amqp.Publishing{
			Headers:         headers,
			ContentType:     delivery.ContentType,
			ContentEncoding: delivery.ContentEncoding,
			DeliveryMode:    amqp.Persistent,
			Priority:        delivery.Priority,
			CorrelationId:   delivery.CorrelationId,
			MessageId:       delivery.MessageId,
			Timestamp:       delivery.Timestamp,
			Type:            delivery.Type,
			AppId:           delivery.AppId,
			Body:            delivery.Body,
		},
	)
}

func (a *Adapter) retry(
	ctx context.Context,
	delivery amqp.Delivery,
) error {
	nextAttempt := retryCount(delivery.Headers) + 1

	if nextAttempt > a.cfg.MaxRetries {
		return a.deadLetter(ctx, delivery, nextAttempt)
	}

	if err := a.republish(
		ctx,
		delivery,
		a.cfg.RetryExchange,
		a.cfg.RetryRoutingKey,
		nextAttempt,
	); err != nil {
		return fmt.Errorf("publish retry: %w", err)
	}

	return delivery.Ack(false)
}

func (a *Adapter) deadLetter(
	ctx context.Context,
	delivery amqp.Delivery,
	retries int,
) error {
	if err := a.republish(
		ctx,
		delivery,
		a.cfg.DeadLetterExchange,
		a.cfg.DeadLetterRoutingKey,
		retries,
	); err != nil {
		return fmt.Errorf("publish dead letter: %w", err)
	}

	return delivery.Ack(false)
}
