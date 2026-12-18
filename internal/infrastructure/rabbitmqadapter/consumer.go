package rabbitmqadapter

import (
	"context"
	"errors"
	"fmt"
)

type permanent interface {
	Permanent() bool
}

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

	a.consumerMu.Lock()
	defer a.consumerMu.Unlock()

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
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("start click consumer: %w", err)
	}

	for {
		select {
		case <-ctx.Done():
			fmt.Println("consumer is done")
			return nil

		case delivery, ok := <-deliveries:
			if !ok {
				if ctx.Err() != nil {
					return nil
				}

				return errors.New("rabbitmq delivery channel closed")
			}

			if ctx.Err() != nil {
				_ = delivery.Nack(false, true)
				return nil
			}
			fmt.Println("consuming", string(delivery.Body))
			processErr := handler(ctx, delivery.Body)

			if processErr == nil {
				if err := delivery.Ack(false); err != nil {
					return fmt.Errorf("ack click event: %w", err)
				}

				continue
			}

			if ctx.Err() != nil {
				_ = delivery.Nack(false, true)
				return nil
			}

			var permanentErr interface {
				Permanent() bool
			}

			var publishErr error

			if errors.As(processErr, &permanentErr) &&
				permanentErr.Permanent() {
				publishErr = a.deadLetter(
					ctx,
					delivery,
					retryCount(delivery.Headers),
				)
			} else {
				publishErr = a.retry(ctx, delivery)
			}

			if publishErr != nil {
				// The replacement publication wasn't confirmed.
				// Keep the original message recoverable.
				_ = delivery.Nack(false, true)

				return fmt.Errorf(
					"handle failed click event: %w (processing error: %v)",
					publishErr,
					processErr,
				)
			}
		}
	}
}
