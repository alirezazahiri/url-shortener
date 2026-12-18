package rabbitmqadapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"

	"url-shortener/internal/domain/click"
)

func (a *Adapter) Publish(
	ctx context.Context,
	event click.Event,
) error {
	if event.ID == "" {
		return errors.New("click event ID cannot be empty")
	}

	if event.ShortCode == "" {
		return errors.New("short code cannot be empty")
	}

	if event.OccurredAt.IsZero() {
		return errors.New("click event timestamp cannot be zero")
	}

	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal click event: %w", err)
	}

	a.publishMu.Lock()
	defer a.publishMu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}

	err = a.publisherChannel.PublishWithContext(
		ctx,
		"click.events",
		"click.created",
		true,  // mandatory
		false, // immediate (deprecated/unused)
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         body,
		},
	)
	if err != nil {
		return fmt.Errorf("publish click event: %w", err)
	}

	var returned *amqp.Return

	for {
		select {
		case ret, ok := <-a.publisherReturns:
			if !ok {
				return errors.New("rabbitmq return channel closed")
			}

			returned = &ret

		case confirmation, ok := <-a.publisherConfirms:
			if !ok {
				return errors.New("rabbitmq confirmation channel closed")
			}

			if !confirmation.Ack {
				return errors.New("rabbitmq negatively acknowledged message")
			}

			if returned != nil {
				return fmt.Errorf(
					"click event was unroutable: exchange=%s routing_key=%s",
					returned.Exchange,
					returned.RoutingKey,
				)
			}

			// Check for a return notification that may have
			// arrived immediately before the confirmation.
			select {
			case ret, ok := <-a.publisherReturns:
				if !ok {
					return errors.New("rabbitmq return channel closed")
				}

				return fmt.Errorf(
					"click event was unroutable: exchange=%s routing_key=%s",
					ret.Exchange,
					ret.RoutingKey,
				)
			default:
			}

			return nil

		case <-ctx.Done():
			// The broker may already have accepted the message.
			// Do not reuse this channel with an outstanding confirm.
			_ = a.publisherChannel.Close()

			return fmt.Errorf(
				"waiting for publisher confirmation: %w",
				ctx.Err(),
			)
		}
	}
}
