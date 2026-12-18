package rabbitmqadapter

import (
	"context"
	"errors"
	"fmt"
)

type Handler func(
	ctx context.Context,
	body []byte,
) error

func (a *Adapter) Consume(
	ctx context.Context,
	handler Handler,
) error {
	if handler == nil {
		return errors.New("consumer handler cannot be nil")
	}

	prefetch := a.cfg.PrefetchCount
	if prefetch <= 0 {
		prefetch = 10
	}

	if err := a.consumerChannel.Qos(
		prefetch,
		0,
		false,
	); err != nil {
		return fmt.Errorf("configure consumer qos: %w", err)
	}

	deliveries, err := a.consumerChannel.ConsumeWithContext(
		ctx,
		a.cfg.Queue,
		"",
		false, // auto-ack: disabled
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,
	)
	if err != nil {
		return fmt.Errorf("start click consumer: %w", err)
	}

	for {
		select {
		case <-ctx.Done():
			return nil

		case delivery, ok := <-deliveries:
			if !ok {
				if ctx.Err() != nil {
					return nil
				}

				return errors.New("rabbitmq delivery channel closed")
			}

			if ctx.Err() != nil {
				if err := delivery.Nack(false, true); err != nil {
					return fmt.Errorf(
						"requeue delivery during shutdown: %w",
						err,
					)
				}

				return nil
			}

			if err := handler(ctx, delivery.Body); err != nil {
				if ctx.Err() != nil {
					if nackErr := delivery.Nack(false, true); nackErr != nil {
						return fmt.Errorf(
							"requeue delivery during shutdown: %w",
							nackErr,
						)
					}

					return nil
				}

				if nackErr := delivery.Nack(false, false); nackErr != nil {
					return fmt.Errorf(
						"reject failed delivery: %w",
						nackErr,
					)
				}

				continue
			}

			if err := delivery.Ack(false); err != nil {
				return fmt.Errorf(
					"acknowledge click delivery: %w",
					err,
				)
			}
		}
	}
}
