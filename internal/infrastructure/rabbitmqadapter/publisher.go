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
	if event.ID == "" || event.ShortCode == "" || event.OccurredAt.IsZero() {
		return errors.New("invalid click event")
	}

	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal click event: %w", err)
	}

	return a.publishConfirmed(
		ctx,
		a.cfg.Exchange,
		a.cfg.RoutingKey,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			MessageId:    event.ID,
			Body:         body,
		},
	)
}

func (a *Adapter) publishConfirmed(
	ctx context.Context,
	exchange string,
	routingKey string,
	publishing amqp.Publishing,
) error {
	a.publishMu.Lock()
	defer a.publishMu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}

	err := a.publisherChannel.PublishWithContext(
		ctx,
		exchange,
		routingKey,
		true,
		false,
		publishing,
	)
	if err != nil {
		return fmt.Errorf("publish message: %w", err)
	}

	for {
		select {
		case ret, ok := <-a.publisherReturns:
			if !ok {
				return errors.New("publisher return channel closed")
			}

			return fmt.Errorf(
				"unroutable message: exchange=%s routing_key=%s",
				ret.Exchange,
				ret.RoutingKey,
			)

		case confirmation, ok := <-a.publisherConfirms:
			if !ok {
				return errors.New("publisher confirmation channel closed")
			}

			if !confirmation.Ack {
				return errors.New("message negatively acknowledged")
			}

			// RabbitMQ sends a return before the confirm
			// for an unroutable mandatory publication.
			select {
			case ret, ok := <-a.publisherReturns:
				if !ok {
					return errors.New("publisher return channel closed")
				}

				return fmt.Errorf(
					"unroutable message: exchange=%s routing_key=%s",
					ret.Exchange,
					ret.RoutingKey,
				)
			default:
			}

			return nil

		case <-ctx.Done():
			// The publication outcome is now ambiguous.
			// Retire this channel rather than risk consuming
			// a stale confirmation for another message.
			_ = a.publisherChannel.Close()

			return fmt.Errorf(
				"waiting for publisher confirmation: %w",
				ctx.Err(),
			)
		}
	}
}
