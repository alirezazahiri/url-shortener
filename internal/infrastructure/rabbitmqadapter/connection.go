package rabbitmqadapter

import (
	"errors"
	"fmt"
	"sync"
	"url-shortener/internal/config"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Adapter struct {
	conn *amqp.Connection

	publisherChannel *amqp.Channel
	consumerChannel  *amqp.Channel

	publisherConfirms <-chan amqp.Confirmation
	publisherReturns  <-chan amqp.Return

	publishMu  sync.Mutex
	consumerMu sync.Mutex
	closeOnce  sync.Once

	cfg config.RabbitMQConfig
}

func New(cfg config.RabbitMQConfig) (*Adapter, error) {
	if cfg.URL == "" {
		return nil, errors.New("rabbitmq URL cannot be empty")
	}

	conn, err := amqp.Dial(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("connect to rabbitmq: %w", err)
	}

	publisherChannel, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("create publisher channel: %w", err)
	}

	consumerChannel, err := conn.Channel()
	if err != nil {
		publisherChannel.Close()
		conn.Close()
		return nil, fmt.Errorf("create consumer channel: %w", err)
	}

	if err := publisherChannel.Confirm(false); err != nil {
		consumerChannel.Close()
		publisherChannel.Close()
		conn.Close()

		return nil, fmt.Errorf(
			"enable publisher confirms: %w",
			err,
		)
	}

	confirms := publisherChannel.NotifyPublish(
		make(chan amqp.Confirmation, 1),
	)

	returns := publisherChannel.NotifyReturn(
		make(chan amqp.Return, 1),
	)

	return &Adapter{
		conn:              conn,
		publisherChannel:  publisherChannel,
		consumerChannel:   consumerChannel,
		publisherConfirms: confirms,
		publisherReturns:  returns,
		cfg:               cfg,
	}, nil
}

func (a *Adapter) Close() error {
	var closeErr error

	a.closeOnce.Do(func() {
		if err := a.consumerChannel.Close(); err != nil {
			closeErr = err
		}

		if err := a.publisherChannel.Close(); err != nil &&
			closeErr == nil {
			closeErr = err
		}

		if err := a.conn.Close(); err != nil &&
			closeErr == nil {
			closeErr = err
		}
	})

	return closeErr
}
